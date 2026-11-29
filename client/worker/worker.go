// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package worker

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	registryservicecontrolv1 "go.microcore.dev/registry-control-contract/gen/microcore/registry/service/control/v1"
	rerrors "go.microcore.dev/runtime/errors"
	"go.microcore.dev/runtime/transport/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/types/descriptorpb"
)

type (
	// Worker defines the interface for the registry client worker.
	Worker interface {
		Run(ctx context.Context)
	}

	// WorkerConfig provides client worker configuration.
	WorkerConfig struct {
		Config                 *Config
		InstancesServiceClient registryservicecontrolv1.InstancesServiceClient
		Logger                 *slog.Logger
		Token                  string
		Name                   string
		Version                string
		ServiceDescriptors     *descriptorpb.FileDescriptorSet
		RoutingDescriptor      *descriptorpb.FileDescriptorProto
		Host                   string
		Port                   uint32
	}

	worker struct {
		config                 *Config
		instancesServiceClient registryservicecontrolv1.InstancesServiceClient
		logger                 *slog.Logger
		token                  string
		name                   string
		version                string
		serviceDescriptors     *descriptorpb.FileDescriptorSet
		routingDescriptor      *descriptorpb.FileDescriptorProto
		host                   string
		port                   uint32
		instance               atomic.Value
	}

	backoffData struct {
		currentState string
		newState     string
		backoff      time.Duration
		initial      time.Duration
		maximum      time.Duration
		mul          int64
	}
)

const (
	backoffJitter = 0.2

	stateActive = "active"
	stateIdle   = "idle"
	stateError  = "error"
)

// NewWorker creates a new instance of the client worker.
func NewWorker(
	config *WorkerConfig,
) (Worker, error) { //nolint:iface // keep interface as abstraction
	// Validate
	if config == nil {
		return nil, errors.New("config is nil")
	}

	if config.Config == nil {
		return nil, errors.New("client config is nil")
	}

	if config.InstancesServiceClient == nil {
		return nil, errors.New("instances service client is nil")
	}

	if config.Logger == nil {
		return nil, errors.New("logger is nil")
	}

	if config.Token == "" {
		return nil, errors.New("token is empty")
	}

	if config.Name == "" {
		return nil, errors.New("name is empty")
	}

	if config.Version == "" {
		return nil, errors.New("version is empty")
	}

	if config.ServiceDescriptors == nil {
		return nil, errors.New("service descriptors is empty")
	}

	if config.RoutingDescriptor == nil {
		return nil, errors.New("routing descriptor is empty")
	}

	if config.Host == "" {
		return nil, errors.New("host is empty")
	}

	if config.Port < 1 || config.Port > 65535 {
		return nil, errors.New("invalid port")
	}

	worker := &worker{
		config:                 config.Config,
		instancesServiceClient: config.InstancesServiceClient,
		logger:                 config.Logger,
		token:                  config.Token,
		name:                   config.Name,
		version:                config.Version,
		serviceDescriptors:     config.ServiceDescriptors,
		routingDescriptor:      config.RoutingDescriptor,
		host:                   config.Host,
		port:                   config.Port,
	}

	worker.instance.Store(uuid.Nil)

	return worker, nil
}

// Run starts the service registration and heartbeat workers.
func (w *worker) Run(ctx context.Context) {
	go w.runRegister(ctx)
	go w.runHeartbeat(ctx)
}

// runRegister maintains the service instance registration.
func (w *worker) runRegister(
	ctx context.Context,
) {
	// Set initial state
	state := stateActive
	backoff := w.config.Register.Initial

	w.logger.InfoContext(
		ctx,
		"started",
		slog.String("worker", "register"),
		slog.Group(
			"backoff",
			slog.Duration("initial", w.config.Register.Initial),
			slog.Group(
				"error",
				slog.Duration("max", w.config.Register.Error.Max),
				slog.Int64("multiplier", w.config.Register.Error.Multiplier),
			),
			slog.Group(
				"idle",
				slog.Duration("max", w.config.Register.Idle.Max),
				slog.Int64("multiplier", w.config.Register.Idle.Multiplier),
			),
		),
	)

	for {
		// Shutdown handle
		if ctx.Err() != nil {
			w.termLog(ctx, "register")
			return
		}

		instance, ok := w.instance.Load().(uuid.UUID)
		if !ok {
			instance = uuid.Nil
		}

		if instance == uuid.Nil {
			if instance, err := w.register(ctx); err != nil {
				state, backoff = w.incBackoff(
					backoffData{
						currentState: state,
						newState:     stateError,
						backoff:      backoff,
						initial:      w.config.Register.Initial,
						maximum:      w.config.Register.Error.Max,
						mul:          w.config.Register.Error.Multiplier,
					},
				)

				w.logger.ErrorContext(
					ctx,
					"error",
					slog.String("worker", "register"),
					slog.Any("error", err),
				)
			} else {
				w.instance.Store(instance)

				state = stateIdle
				backoff = w.config.Register.Initial

				w.logger.InfoContext(
					ctx,
					"success",
					slog.String("worker", "register"),
					slog.String("id", instance.String()),
				)
			}
		} else {
			state, backoff = w.incBackoff(
				backoffData{
					currentState: state,
					newState:     stateIdle,
					backoff:      backoff,
					initial:      w.config.Register.Initial,
					maximum:      w.config.Register.Idle.Max,
					mul:          w.config.Register.Idle.Multiplier,
				},
			)
		}

		select {
		case <-time.After(backoff):
		case <-ctx.Done():
			w.termLog(ctx, "register")
			return
		}
	}
}

// runHeartbeat maintains the service instance heartbeat.
func (w *worker) runHeartbeat(
	ctx context.Context,
) {
	// Set initial state
	state := stateActive
	backoff := w.config.Heartbeat.Initial

	w.logger.InfoContext(
		ctx,
		"started",
		slog.String("worker", "heartbeat"),
		slog.Group(
			"backoff",
			slog.Duration("initial", w.config.Heartbeat.Initial),
			slog.Group(
				"error",
				slog.Duration("max", w.config.Heartbeat.Error.Max),
				slog.Int64("multiplier", w.config.Heartbeat.Error.Multiplier),
			),
			slog.Group(
				"idle",
				slog.Duration("max", w.config.Heartbeat.Idle.Max),
				slog.Int64("multiplier", w.config.Heartbeat.Idle.Multiplier),
			),
		),
	)

	for {
		// Shutdown handle
		if ctx.Err() != nil {
			w.termLog(ctx, "heartbeat")
			return
		}

		instance, ok := w.instance.Load().(uuid.UUID)
		if !ok {
			instance = uuid.Nil
		}

		if instance == uuid.Nil {
			state, backoff = w.incBackoff(
				backoffData{
					currentState: state,
					newState:     stateIdle,
					backoff:      backoff,
					initial:      w.config.Heartbeat.Initial,
					maximum:      w.config.Heartbeat.Idle.Max,
					mul:          w.config.Heartbeat.Idle.Multiplier,
				},
			)
		} else {
			if err := w.heartbeat(ctx, instance); err != nil {
				if errors.Is(err, rerrors.ErrNotFound) {
					w.instance.Store(uuid.Nil)
					continue
				}

				state, backoff = w.incBackoff(
					backoffData{
						currentState: state,
						newState:     stateError,
						backoff:      backoff,
						initial:      w.config.Heartbeat.Initial,
						maximum:      w.config.Heartbeat.Error.Max,
						mul:          w.config.Heartbeat.Error.Multiplier,
					},
				)

				w.logger.ErrorContext(
					ctx,
					"error",
					slog.String("worker", "heartbeat"),
					slog.Any("error", err),
				)
			} else {
				state = stateActive
				backoff = w.config.Heartbeat.Initial

				w.logger.DebugContext(
					ctx,
					"success",
					slog.String("worker", "heartbeat"),
					slog.String("id", instance.String()),
				)
			}
		}

		select {
		case <-time.After(backoff):
		case <-ctx.Done():
			w.termLog(ctx, "heartbeat")
			return
		}
	}
}

// incBackoff calculates the next polling backoff duration for the worker.
//
// The backoff strategy is state-aware:
//
//   - If the worker transitions into a new state (for example,
//     ACTIVE → IDLE or ERROR → IDLE), the backoff is reset to
//     the configured initial value.
//
//   - If the worker remains in the same state, the backoff grows
//     exponentially using the provided multiplier and is capped
//     by maxBackoff.
//
//   - The resulting value is clamped to at least the configured
//     initial backoff to prevent zero or invalid durations.
//
//   - A bounded random jitter is applied to the final duration
//     to avoid synchronized polling bursts across multiple worker
//     instances (thundering herd problem).
//
// Returns the updated worker state and the next backoff duration.
func (w *worker) incBackoff(
	data backoffData,
) (string, time.Duration) {
	if data.currentState != data.newState {
		data.backoff = data.initial
	}

	next := time.Duration(
		max(
			int64(data.initial),
			min(
				int64(data.backoff)*data.mul,
				int64(data.maximum),
			),
		),
	)

	delta := int64(float64(next) * backoffJitter)

	if delta <= 0 {
		return data.newState, next
	}

	// Random value in [-delta, +delta]
	offset := rand.Int64N(delta*2+1) - delta //nolint:gosec // jitter does not require cryptographic randomness

	return data.newState, next + time.Duration(offset)
}

func (w *worker) register(
	ctx context.Context,
) (uuid.UUID, error) {
	// Send request
	instance, err := w.instancesServiceClient.RegisterInstance(
		w.outgoingContext(ctx),
		&registryservicecontrolv1.RegisterInstanceRequest{
			Name:    w.name,
			Version: w.version,
			Descriptors: &registryservicecontrolv1.RegisterInstanceRequest_Descriptors{
				Services: w.serviceDescriptors,
				Routing:  w.routingDescriptor,
			},
			Host: w.host,
			Port: w.port,
		},
	)
	if err != nil {
		return uuid.Nil, fmt.Errorf("register instance: %w", grpc.ParseError(err))
	}

	id, err := uuid.Parse(instance.GetId())
	if err != nil {
		return uuid.Nil, fmt.Errorf("parse instance id: %w", err)
	}

	return id, nil
}

func (w *worker) heartbeat(
	ctx context.Context,
	instance uuid.UUID,
) error {
	// Send request
	if _, err := w.instancesServiceClient.HeartbeatInstance(
		w.outgoingContext(ctx),
		&registryservicecontrolv1.HeartbeatInstanceRequest{
			Id: instance.String(),
		},
	); err != nil {
		return fmt.Errorf("heartbeat instance: %w", grpc.ParseError(err))
	}

	return nil
}

func (w *worker) outgoingContext(
	ctx context.Context,
) context.Context {
	return metadata.NewOutgoingContext(
		ctx,
		metadata.Pairs(
			"authorization", "Bearer "+w.token,
		),
	)
}

func (w *worker) termLog(
	ctx context.Context,
	name string,
) {
	w.logger.InfoContext(
		ctx,
		"terminated",
		slog.String("worker", name),
	)
}
