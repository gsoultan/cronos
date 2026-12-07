// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// relayquery runs one relayed statement and reads every row into an answer.

package boot

import (
	"context"
	"time"

	"github.com/gsoultan/cronos/internal/adapter/driver/registry"
	"github.com/gsoultan/cronos/internal/core/worker"
)

// runRelayed runs a relayed statement under the source's own limits. The row cap
// is the source's, applied by the executor, so an answer is never larger than
// the same query run on the platform would have been.
func runRelayed(ctx context.Context, reg *registry.Registry, job worker.Job) worker.Answer {
	args := make([]any, len(job.Args))
	for i, c := range job.Args {
		v, err := c.Value()
		if err != nil {
			return worker.Answer{Error: err.Error()}
		}
		args[i] = v
	}
	started := time.Now()
	rows, err := reg.Answer(ctx, job.Source, job.SQL, args)
	if err != nil {
		return worker.Answer{Error: err.Error()}
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		return worker.Answer{Error: err.Error()}
	}
	out := worker.Answer{Columns: columns}
	cells := make([]any, len(columns))
	into := make([]any, len(columns))
	for i := range cells {
		into[i] = &cells[i]
	}
	for rows.Next() {
		if err := rows.Scan(into...); err != nil {
			return worker.Answer{Error: err.Error()}
		}
		row := make([]worker.Cell, len(cells))
		for i, v := range cells {
			row[i] = worker.CellOf(v)
		}
		out.Rows = append(out.Rows, row)
	}
	out.Took = time.Since(started)
	out.Error = errText(rows.Err())
	return out
}
