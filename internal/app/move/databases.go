// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Databases reads and writes tables in a project's datasources.

package move

import (
	"context"

	"github.com/gsoultan/cronos/internal/core/tables"
)

// Databases reads and writes tables in a project's datasources.
type Databases interface {
	Describe(ctx context.Context, p tables.Place) (tables.Table, error)
	Measure(ctx context.Context, p tables.Place, t tables.Table, distinct []string, date string) (tables.Stats, error)
	Make(ctx context.Context, p tables.Place, ddl []string) error
	Copy(ctx context.Context, from, to tables.Place, t tables.Table, tu tables.Tuning) (int64, error)
}
