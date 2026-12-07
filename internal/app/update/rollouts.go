// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Rollouts is where heartbeats and the rollout in progress are kept.

package update

import "context"

// Rollouts keeps every server's heartbeat and the one rollout in progress.
type Rollouts interface {
	Heartbeat(ctx context.Context, i Instance) error
	Instances(ctx context.Context) ([]Instance, error)
	// Rollout reads the rollout and its revision; false when there is none.
	Rollout(ctx context.Context) (Rollout, int64, bool, error)
	// SaveRollout writes it if the revision is still rev (0: none yet), and
	// reports whether it did.
	SaveRollout(ctx context.Context, r Rollout, rev int64) (bool, error)
}
