// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// The one worker that reads queued plans and keeps what the database said.

package workload

import (
	"context"
	"time"

	"github.com/gsoultan/cronos/internal/core/workload"
)

// Run reads queued plans one at a time until ctx ends. One worker, so plan
// reading never takes more than one connection from any database at once.
func (i *Inspections) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case j := <-i.queue:
			i.inspect(ctx, j)
		}
	}
}

/*
inspect reads one plan and saves it.

A database that would not plan the statement is kept too, with its message
scrubbed — a value quoted in an error is still a value — because "this
source refused EXPLAIN" is something the page has to be able to say.
*/
func (i *Inspections) inspect(ctx context.Context, j job) {
	got, err := j.in.Inspect(ctx, j.p)
	if err != nil {
		got = workload.Inspection{Error: workload.Scrub(err.Error())}
	}
	got.Org, got.Project, got.Source = j.s.Org, j.s.Project, j.s.Source
	got.Driver = j.s.Driver
	got.Fingerprint = workload.Fingerprint(j.s.Statement)
	got.ReadAt = i.now().UTC()
	got.TookMS = float64(j.s.Took) / float64(time.Millisecond)
	if err := i.store.SavePlan(ctx, got); err != nil {
		i.log.Warn("workload: saving a plan failed", "err", err)
	}
}
