// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Store is where rollups are kept between flushes and read back from.

package workload

import (
	"context"
	"time"

	"github.com/gsoultan/cronos/internal/core/workload"
)

// Store is where rollups are kept and read back from.
//
// Declared here, where it is consumed. Every read names the organization, and
// the projects inside it, because the tenant is where to look and a read that
// must be told cannot forget.
type Store interface {
	PlanStore
	AppliedStore
	// SaveWorkload adds rollups to whatever is stored under their keys and
	// records statements not seen before.
	SaveWorkload(ctx context.Context, rollups []workload.Rollup, statements []workload.Statement) error
	// Rollups reads an organization's rollups since a time. Projects narrows
	// it; nil means every project in the organization.
	Rollups(ctx context.Context, org string, projects []string, since time.Time) ([]workload.Rollup, error)
	// Statements reads the statements those rollups name.
	Statements(ctx context.Context, org string, projects []string) ([]workload.Statement, error)
	// PruneWorkload removes rollups from before a time, and statements no
	// rollup names any more.
	PruneWorkload(ctx context.Context, before time.Time) (int64, error)
}
