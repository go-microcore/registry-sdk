// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package interceptor

import (
	"context"
	"errors"
	"fmt"

	registrycontext "go.microcore.dev/registry-sdk/context"
	registrymethods "go.microcore.dev/registry-sdk/grpc/interceptor/methods"
	grpcserver "go.microcore.dev/runtime/transport/grpc/server"
	"google.golang.org/grpc"
)

type (
	// Interceptor defines the interface for the GRPC auth interceptor.
	Interceptor interface {
		UnaryHandle(
			ctx context.Context,
			req any,
			info *grpc.UnaryServerInfo,
			handler grpc.UnaryHandler,
		) (resp any, err error)

		StreamHandle(
			srv any,
			ss grpc.ServerStream,
			info *grpc.StreamServerInfo,
			handler grpc.StreamHandler,
		) error
	}

	// Config provides GRPC registry interceptor configuration.
	Config struct {
		Methods registrymethods.Methods
	}

	interceptor struct {
		methods registrymethods.Methods
	}
)

// NewInterceptor creates a new instance of the interceptor.
func NewInterceptor(
	config *Config,
) (Interceptor, error) { //nolint:iface // keep interface as abstraction
	// Validate
	if config == nil {
		return nil, errors.New("config is nil")
	}

	if config.Methods == nil {
		return nil, errors.New("methods is empty")
	}

	interceptor := &interceptor{
		methods: config.Methods,
	}

	return interceptor, nil
}

func (i *interceptor) UnaryHandle(
	ctx context.Context,
	req any,
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (any, error) {
	// Resolve method
	method, err := i.methods.Resolve(ctx, info.FullMethod)
	if err != nil {
		return nil, fmt.Errorf("resolve method: %w", err)
	}

	// Method not found
	if method == nil {
		return handler(ctx, req)
	}

	// Set context
	ctx = registrycontext.SetContext(
		ctx,
		&registrycontext.Context{
			Service:   method.Service,
			Namespace: method.Namespace,
			Resource:  method.Resource,
			Action:    method.Action,
		},
	)

	return handler(ctx, req)
}

// StreamHandle authorizes stream GRPC requests.
func (i *interceptor) StreamHandle(
	srv any,
	ss grpc.ServerStream,
	info *grpc.StreamServerInfo,
	handler grpc.StreamHandler,
) error {
	// Resolve method
	method, err := i.methods.Resolve(ss.Context(), info.FullMethod)
	if err != nil {
		return fmt.Errorf("resolve method: %w", err)
	}

	// Method not found
	if method == nil {
		return handler(srv, ss)
	}

	// Set context
	ctx := registrycontext.SetContext(
		ss.Context(),
		&registrycontext.Context{
			Service:   method.Service,
			Namespace: method.Namespace,
			Resource:  method.Resource,
			Action:    method.Action,
		},
	)

	return handler(
		srv,
		&grpcserver.ServerStreamWithContext{
			ServerStream: ss,
			Ctx:          ctx,
		},
	)
}
