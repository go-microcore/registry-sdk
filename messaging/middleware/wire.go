//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package middleware

import (
	"fmt"

	"github.com/google/wire"
)

type Options struct {
	Service string
}

func Init(opts *Options) (Middleware, error) {
	wire.Build(
		newMiddleware,
	)
	return nil, nil
}

func newMiddleware(
	opts *Options,
) (Middleware, error) {
	i, err := NewMiddleware(
		&Config{
			Service: opts.Service,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("new registry messaging middleware: %w", err)
	}

	return i, nil
}
