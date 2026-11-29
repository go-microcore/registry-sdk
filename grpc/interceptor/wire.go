//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package interceptor

import (
	"fmt"

	"github.com/google/wire"
	registrymethods "go.microcore.dev/registry-sdk/grpc/interceptor/methods"
)

type Options struct {
	Methods registrymethods.Methods
}

func Init(opts *Options) (Interceptor, error) {
	wire.Build(
		newInterceptor,
	)
	return nil, nil
}

func newInterceptor(
	opts *Options,
) (Interceptor, error) {
	i, err := NewInterceptor(
		&Config{
			Methods: opts.Methods,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("new registry grpc interceptor: %w", err)
	}

	return i, nil
}
