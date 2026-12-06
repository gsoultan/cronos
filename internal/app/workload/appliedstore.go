// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// AppliedStore keeps the fixes that were made.

package workload

import (
	"context"
	"time"

	"github.com/gsoultan/cronos/internal/core/advice"
)

// AppliedStore keeps the fixes that were made, by Cronos or by hand.
type AppliedStore interface {
	// SaveApplied replaces what is kept for the fix.
	SaveApplied(ctx context.Context, a advice.Applied) error
	// Applied reads an organization's fixes made since a time, newest first.
	Applied(ctx context.Context, org string, since time.Time) ([]advice.Applied, error)
	// PruneApplied removes fixes made before a time.
	PruneApplied(ctx context.Context, before time.Time) (int64, error)
}
