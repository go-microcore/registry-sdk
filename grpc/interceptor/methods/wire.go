//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package methods

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/google/wire"
	"go.microcore.dev/runtime/log"
	"go.microcore.dev/runtime/messaging"
)

type (
	Options struct {
		MessagingManager messaging.Manager
	}
)

func Init(ctx context.Context, opts *Options) (Methods, error) {
	wire.Build(
		newLogger,
		newMethods,
	)
	return nil, nil
}

func newLogger() *slog.Logger {
	return log.New("registry/sdk/grpc/interceptor/methods")
}

func newMethods(
	ctx context.Context,
	opts *Options,
	logger *slog.Logger,
) (Methods, error) {
	r, err := NewMethods(
		ctx,
		&MethodsConfig{
			Logger:           logger,
			MessagingManager: opts.MessagingManager,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("new registry interceptor methods: %w", err)
	}

	return r, nil
}
