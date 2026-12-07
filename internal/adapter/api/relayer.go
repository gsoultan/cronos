// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Relayer is the worker's side of a relayed query, as the API needs it.

package api

import (
	"context"
	"time"

	"github.com/gsoultan/cronos/internal/core/worker"
)

// Relayer hands a worker the queries waiting for it and takes its answers.
type Relayer interface {
	Take(ctx context.Context, w worker.Worker, wait time.Duration) ([]worker.Job, error)
	Finish(ctx context.Context, w worker.Worker, id string, answer worker.Answer) error
}
