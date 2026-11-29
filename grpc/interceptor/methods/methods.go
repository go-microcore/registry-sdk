// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package methods

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync/atomic"

	"github.com/vmihailenco/msgpack"
	"go.microcore.dev/registry-service/pkg/domain"
	"go.microcore.dev/runtime/messaging"
)

type (
	// Methods defines the interface for the interceptor methods.
	Methods interface {
		Resolve(
			ctx context.Context,
			method string,
		) (*Method, error)
	}

	// MethodsConfig provides methods configuration.
	MethodsConfig struct {
		Logger           *slog.Logger
		MessagingManager messaging.Manager
	}

	methods struct {
		logger   *slog.Logger
		snapshot atomic.Value
	}

	// Method provides method details.
	Method struct {
		Service   string
		Namespace string
		Resource  string
		Action    string
	}
)

const (
	snapshotChannel = "registry:sync:methods:snapshot"
	syncChannel     = "registry:sync"
)

// NewMethods creates a new instance of the authorizer methods.
func NewMethods(
	ctx context.Context,
	config *MethodsConfig,
) (*methods, error) {
	// Validate
	if config == nil {
		return nil, errors.New("config is nil")
	}

	if config.Logger == nil {
		return nil, errors.New("logger is nil")
	}

	if config.MessagingManager == nil {
		return nil, errors.New("messaging manager is nil")
	}

	// Create methods
	methods := &methods{
		logger:   config.Logger,
		snapshot: atomic.Value{},
	}

	// New router
	router, err := messaging.NewRouter(snapshotChannel)
	if err != nil {
		return nil, fmt.Errorf("new sync snapshot router: %w", err)
	}

	// Set router middleware
	router.WithMiddlewares(
		messaging.RecoveryMiddleware,
		messaging.LoggingMiddleware,
		messaging.ErrorsMiddleware,
	)

	// Register update snapshot handler
	if err := router.RegisterHandler(
		messaging.WithDescriptor(
			messaging.Descriptor{
				Namespace: "Interceptor",
				Resource:  "Methods",
				Action:    "UpdateSnapshot",
			},
		),
		messaging.WithRawHandler(methods.updateSnapshot),
	); err != nil {
		return nil, fmt.Errorf("register update snapshot handler: %w", err)
	}

	// Subscribe router
	if err := config.MessagingManager.Subscribe(
		ctx,
		router,
	); err != nil {
		return nil, fmt.Errorf("init messaging registry router subscribe: %w", err)
	}

	// Sync snapshot
	if err := config.MessagingManager.Publish(
		ctx,
		syncChannel,
		messaging.Message{
			Descriptor: messaging.Descriptor{
				Namespace: "Interceptor",
				Resource:  "Methods",
				Action:    "Sync",
			},
			Headers: messaging.Headers{},
			Body:    nil,
		},
	); err != nil {
		return nil, fmt.Errorf("sync snapshot: %w", err)
	}

	return methods, nil
}

func (p *methods) Resolve(
	ctx context.Context,
	method string,
) (*Method, error) {
	// Validate
	if strings.TrimSpace(method) == "" {
		return nil, ErrInvalidMethod
	}

	// Load snapshot
	snapshot, err := p.loadSnapshot()
	if err != nil {
		return nil, fmt.Errorf("load snapshot: %w", err)
	}

	// Get method
	m, ok := snapshot[method]
	if !ok {
		return nil, nil
	}

	return m, nil
}

func (p *methods) updateSnapshot(
	ctx context.Context,
	payload []byte,
) error {
	// Unmarshal methods
	var methods []domain.Method

	if err := msgpack.Unmarshal(payload, &methods); err != nil {
		p.logger.ErrorContext(
			ctx,
			"unmarshal methods",
			slog.Any("error", err),
		)

		return fmt.Errorf("unmarshal methods: %w", err)
	}

	// Build snapshot
	snapshot := make(map[string]*Method, len(methods))

	for i, p := range methods {
		snapshot[methods[i].Method] = &Method{
			Service:   p.Action.Service.Name,
			Namespace: p.Action.Namespace,
			Resource:  p.Action.Resource,
			Action:    p.Action.Action,
		}
	}

	// Store compiled snapshot
	p.snapshot.Store(snapshot)

	return nil
}

// Snapshot returns the current compiled projection snapshot.
func (p *methods) loadSnapshot() (map[string]*Method, error) {
	snapshot, ok := p.snapshot.Load().(map[string]*Method)
	if !ok {
		return nil, ErrSnapshotNotReady
	}

	return snapshot, nil
}
