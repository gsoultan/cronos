// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Inspecting is an executor that can also read how its database plans a query.

package sql

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/gsoultan/cronos/internal/core/query"
	"github.com/gsoultan/cronos/internal/core/workload"
)

// planReader reads a statement's plan from a database: explain.Inspector.
type planReader interface {
	Inspect(ctx context.Context, db *sql.DB, statement string, args []any) (workload.Inspection, error)
}

/*
Inspecting is an executor that can also read how its database plans a query.

Its own type rather than a field on Executor, so that "can this read plans"
is a question the type answers: an executor over DuckDB federation, or over a
database no reader speaks, is a plain Executor and is never asked.
*/
type Inspecting struct {
	*Executor
	plans planReader
}

// Inspecting is e, able to read plans with r.
func (e *Executor) Inspecting(r planReader) *Inspecting {
	return &Inspecting{Executor: e, plans: r}
}

// Inspect reads how the database would run p: the same compiled statement and
// arguments that ran, so the same row-level security, and never executed.
func (i *Inspecting) Inspect(ctx context.Context, p query.Plan) (workload.Inspection, error) {
	if p.Empty() {
		return workload.Inspection{}, fmt.Errorf("sql: refusing to inspect an uncompiled plan")
	}
	return i.plans.Inspect(ctx, i.db, p.SQL(), p.Args())
}
