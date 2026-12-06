// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Store is what fleet needs to keep its workers.

package fleet

import (
	"context"
	"time"

	"github.com/gsoultan/cronos/internal/core/worker"
)

// Store keeps workers and the hashes of their credentials.
type Store interface {
	CreateWorker(ctx context.Context, w worker.Worker, enrollHash string, expires time.Time) error
	Workers(ctx context.Context) ([]worker.Worker, error)
	Worker(ctx context.Context, id string) (worker.Worker, error)
	SetServes(ctx context.Context, id string, serves []worker.Serve) error
	SetEnrollment(ctx context.Context, id, enrollHash string, expires time.Time) error
	// Enroll spends the token and records the key, both or neither.
	Enroll(ctx context.Context, enrollHash, keyHash string, at time.Time) (worker.Worker, error)
	// ByKey is the worker holding a key, ErrKey if none or revoked.
	ByKey(ctx context.Context, keyHash string) (worker.Worker, error)
	Seen(ctx context.Context, id, version string, at time.Time) error
	DeleteWorker(ctx context.Context, id string) error
}
