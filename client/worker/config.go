// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package worker

import (
	"time"

	"go.microcore.dev/runtime/config/env"
)

const (
	// Register.

	// DefaultRegisterBackoffInitial is the initial backoff duration for the register.
	DefaultRegisterBackoffInitial = 1 * time.Second

	// DefaultRegisterBackoffErrorMax is the maximum backoff duration after register errors.
	DefaultRegisterBackoffErrorMax = 30 * time.Second

	// DefaultRegisterBackoffErrorMultiplier is the multiplier for register error backoff.
	DefaultRegisterBackoffErrorMultiplier = int64(2)

	// DefaultRegisterBackoffIdleMax is the maximum backoff duration while the register is idle.
	DefaultRegisterBackoffIdleMax = 30 * time.Second

	// DefaultRegisterBackoffIdleMultiplier is the multiplier for register idle backoff.
	DefaultRegisterBackoffIdleMultiplier = int64(2)

	// Heartbeat.

	// DefaultHeartbeatBackoffInitial is the initial backoff duration for heartbeat processing.
	DefaultHeartbeatBackoffInitial = 5 * time.Second

	// DefaultHeartbeatBackoffErrorMax is the maximum backoff duration after heartbeat errors.
	DefaultHeartbeatBackoffErrorMax = 30 * time.Second

	// DefaultHeartbeatBackoffErrorMultiplier is the multiplier for heartbeat error backoff.
	DefaultHeartbeatBackoffErrorMultiplier = int64(2)

	// DefaultHeartbeatBackoffIdleMax is the maximum backoff duration while heartbeat processing is idle.
	DefaultHeartbeatBackoffIdleMax = 30 * time.Second

	// DefaultHeartbeatBackoffIdleMultiplier is the multiplier for heartbeat idle backoff.
	DefaultHeartbeatBackoffIdleMultiplier = int64(2)
)

type (
	// Config defines the worker configuration.
	Config struct {
		Register  *ConfigBackoff
		Heartbeat *ConfigBackoff
	}

	// ConfigBackoff defines backoff settings.
	ConfigBackoff struct {
		Initial time.Duration
		Error   *ConfigBackoffError
		Idle    *ConfigBackoffIdle
	}

	// ConfigBackoffError defines error backoff settings.
	ConfigBackoffError struct {
		Max        time.Duration
		Multiplier int64
	}

	// ConfigBackoffIdle defines idle backoff settings.
	ConfigBackoffIdle struct {
		Max        time.Duration
		Multiplier int64
	}
)

// NewConfig returns the default registry client configuration.
func NewConfig() *Config {
	return &Config{
		Register: &ConfigBackoff{
			Initial: env.DurDefault(
				"REGISTRY_REGISTER_BACKOFF_INITIAL",
				DefaultRegisterBackoffInitial,
			),
			Error: &ConfigBackoffError{
				Max: env.DurDefault(
					"REGISTRY_REGISTER_BACKOFF_ERROR_MAX",
					DefaultRegisterBackoffErrorMax,
				),
				Multiplier: env.Int64Default(
					"REGISTRY_REGISTER_BACKOFF_ERROR_MULTIPLIER",
					DefaultRegisterBackoffErrorMultiplier,
				),
			},
			Idle: &ConfigBackoffIdle{
				Max: env.DurDefault(
					"REGISTRY_REGISTER_BACKOFF_IDLE_MAX",
					DefaultRegisterBackoffIdleMax,
				),
				Multiplier: env.Int64Default(
					"REGISTRY_REGISTER_BACKOFF_IDLE_MULTIPLIER",
					DefaultRegisterBackoffIdleMultiplier,
				),
			},
		},
		Heartbeat: &ConfigBackoff{
			Initial: env.DurDefault(
				"REGISTRY_HEARTBEAT_BACKOFF_INITIAL",
				DefaultHeartbeatBackoffInitial,
			),
			Error: &ConfigBackoffError{
				Max: env.DurDefault(
					"REGISTRY_HEARTBEAT_BACKOFF_ERROR_MAX",
					DefaultHeartbeatBackoffErrorMax,
				),
				Multiplier: env.Int64Default(
					"REGISTRY_HEARTBEAT_BACKOFF_ERROR_MULTIPLIER",
					DefaultHeartbeatBackoffErrorMultiplier,
				),
			},
			Idle: &ConfigBackoffIdle{
				Max: env.DurDefault(
					"REGISTRY_HEARTBEAT_BACKOFF_IDLE_MAX",
					DefaultHeartbeatBackoffIdleMax,
				),
				Multiplier: env.Int64Default(
					"REGISTRY_HEARTBEAT_BACKOFF_IDLE_MULTIPLIER",
					DefaultHeartbeatBackoffIdleMultiplier,
				),
			},
		},
	}
}
