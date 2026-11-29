// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package context

import (
	"context"
)

type (
	registryContextKey struct{}

	// Context stores registry operation data.
	Context struct {
		Service   string
		Namespace string
		Resource  string
		Action    string
	}
)

// SetContext stores registry data in the context.
func SetContext(
	ctx context.Context,
	data *Context,
) context.Context {
	return context.WithValue(
		ctx,
		registryContextKey{},
		data,
	)
}

// GetContext returns registry data attached to the context.
func GetContext(
	ctx context.Context,
) (*Context, bool) {
	data, ok := ctx.Value(registryContextKey{}).(*Context)
	return data, ok
}
