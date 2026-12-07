// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Backups is what copies the store before the first server migrates it.

package update

import "context"

// Backups takes the backup an update starts with.
type Backups interface {
	Ready() error
	Take(ctx context.Context, label string) (string, error)
}
