// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Store is where the policy, the last check and the history are kept.

package update

import (
	"context"

	"github.com/gsoultan/cronos/internal/core/release"
)

/*
Store keeps what has to survive a restart and be the same on every server.

In the database rather than in memory, because the page is answered by
whichever replica the load balancer picked, and a policy one replica forgot
would be a policy that holds two times out of three.
*/
type Store interface {
	UpdatePolicy(ctx context.Context) (release.Policy, bool, error)
	SetUpdatePolicy(ctx context.Context, p release.Policy, by string) error
	LastCheck(ctx context.Context) (Check, bool, error)
	SaveCheck(ctx context.Context, c Check) error
	RecordUpdate(ctx context.Context, e Event) error
	UpdateHistory(ctx context.Context, limit int) ([]Event, error)
}
