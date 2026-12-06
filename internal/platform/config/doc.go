// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Package documentation for config.

// Package config reads the server's settings from the environment.
//
// Environment rather than a file, because the two settings that matter — the
// signing key and the database URL — are secrets, and a secret in a file is a
// secret in a backup.
package config
