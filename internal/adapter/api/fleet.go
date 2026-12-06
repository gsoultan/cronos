// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Fleet is what the API may ask about the platform's workers.

package api

import (
	"context"

	"github.com/gsoultan/cronos/internal/core/worker"
)

// Fleet adds, enrolls, recognises and removes workers.
type Fleet interface {
	Add(ctx context.Context, name string, serves []worker.Serve, by string) (worker.Worker, string, error)
	Serve(ctx context.Context, id string, serves []worker.Serve) (worker.Worker, error)
	Reissue(ctx context.Context, id string) (string, error)
	Enroll(ctx context.Context, token string) (worker.Worker, string, error)
	Recognise(ctx context.Context, key, version string) (worker.Worker, error)
	Workers(ctx context.Context) ([]worker.Worker, error)
	Worker(ctx context.Context, id string) (worker.Worker, error)
	Remove(ctx context.Context, id string) error
}
