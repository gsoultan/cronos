// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// The federation stub used when the binary is built without the duckdb tag.

//go:build !duckdb

package duckdb

import (
	"context"
	"time"

	sqldriver "github.com/gsoultan/cronos/internal/adapter/driver/sql"
	"github.com/gsoultan/cronos/internal/core/definition"
)

// Federation is the shape the tagged build provides.
type Federation struct{}

// Open always fails in an untagged build.
func Open(context.Context, map[string]definition.DataSource) (*Federation, error) {
	return nil, ErrNotBuilt
}

// Close is a no-op.
func (*Federation) Close() error { return nil }

// Executor is never reached: Open above never returns a Federation to call it
// on. It exists so the registry compiles against one package rather than two.
func (*Federation) Executor() *sqldriver.Executor { return nil }

// MountSheet always fails in an untagged build. Unreachable through Open, and
// here so the registry compiles against one package.
func (*Federation) MountSheet(context.Context, string, SheetReader, time.Duration, int) error {
	return ErrNotBuilt
}

// Fresh has nothing to refresh.
func (*Federation) Fresh(context.Context) error { return nil }

// Sheets is false: nothing was mounted.
func (*Federation) Sheets() bool { return false }
