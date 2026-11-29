// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package methods

import (
	"go.microcore.dev/runtime/errors"
)

var (
	// ErrSnapshotNotReady indicates that the projection snapshot
	// has not been initialized yet.
	ErrSnapshotNotReady = errors.New(
		errors.ErrPermissionDenied,
		"methods not ready",
		"METHODS_NOT_READY",
	)

	// ErrInvalidMethod indicates the method provided is invalid.
	ErrInvalidMethod = errors.New(
		errors.ErrValidation,
		"invalid method",
		"INVALID_METHOD",
	)
)
