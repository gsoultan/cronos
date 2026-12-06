// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Snapshotter builds what a worker is sent for one organization.

package api

import (
	"context"

	"github.com/gsoultan/cronos/internal/core/worker"
)

// Snapshotter builds what a worker is sent for one organization.
type Snapshotter interface {
	For(ctx context.Context, w worker.Worker, org string, protocol int) (worker.Snapshot, error)
}
