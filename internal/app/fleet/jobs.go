// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Jobs is where a relayed query waits for its worker, and its answer for the
// request that asked.

package fleet

import (
	"context"
	"time"

	"github.com/gsoultan/cronos/internal/core/worker"
)

// Jobs holds relayed queries.
type Jobs interface {
	QueueJob(ctx context.Context, workerID string, job worker.Job, at time.Time) error
	TakeJobs(ctx context.Context, workerID string, most int) ([]worker.Job, error)
	FinishJob(ctx context.Context, workerID, id string, answer worker.Answer) error
	JobAnswer(ctx context.Context, id string) (worker.Answer, bool, error)
	DropJob(ctx context.Context, id string) error
	SweepJobs(ctx context.Context, before time.Time) error
}
