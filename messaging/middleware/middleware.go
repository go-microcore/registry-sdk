// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package middleware

import (
	"context"
	"errors"
	"strings"

	registrycontext "go.microcore.dev/registry-sdk/context"
	"go.microcore.dev/runtime/messaging"
)

type (
	// Middleware defines the interface for the messaging registry middleware.
	Middleware interface {
		Handle(
			ctx context.Context,
			descriptor messaging.Descriptor,
			headers messaging.Headers,
			msg any,
			handler messaging.HandleFn,
		) error
	}

	// Config provides messaging registry middleware configuration.
	Config struct {
		Service string
	}

	middleware struct {
		service string
	}

	handleOptions struct{}

	// Option configures middleware registry behavior.
	Option func(*handleOptions)
)

// NewMiddleware creates a new instance of the middleware.
func NewMiddleware(
	config *Config,
) (Middleware, error) { //nolint:iface // keep interface as abstraction
	// Validate
	if config == nil {
		return nil, errors.New("config is nil")
	}

	if strings.TrimSpace(config.Service) == "" {
		return nil, errors.New("service is empty")
	}

	i := &middleware{
		service: config.Service,
	}

	return i, nil
}

// Handle runs the middleware with the configured auth policy.
func (i *middleware) Handle(
	ctx context.Context,
	descriptor messaging.Descriptor,
	headers messaging.Headers,
	msg any,
	handler messaging.HandleFn,
) error {
	// Set context
	ctx = registrycontext.SetContext(
		ctx,
		&registrycontext.Context{
			Service:   i.service,
			Namespace: descriptor.Namespace,
			Resource:  descriptor.Resource,
			Action:    descriptor.Action,
		},
	)

	return handler(ctx, msg)
}
