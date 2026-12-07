// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Feed is where the list of releases and their files come from.

package update

import (
	"context"

	"github.com/gsoultan/cronos/internal/core/release"
)

// Feed lists releases, newest first, and fetches their files.
type Feed interface {
	Releases(ctx context.Context) ([]release.Release, error)
	// Fetch downloads one file, refusing anything larger than limit bytes.
	Fetch(ctx context.Context, url string, limit int64) ([]byte, error)
}
