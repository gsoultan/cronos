// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// History is the versions a definition has been saved at.

package publish

import (
	"context"
	"time"

	"github.com/gsoultan/cronos/internal/core/principal"
)

// History is the versions a definition has been saved at, and the bytes of
// each. A store that keeps none does not implement it.
type History interface {
	Revisions(ctx context.Context, pr principal.Principal, kind, name string) ([]Revision, error)
	AtVersion(ctx context.Context, pr principal.Principal, kind, name, version string) ([]byte, error)
}

// Revision is one version of a definition: when it was last saved and by
// whom. Saving an earlier version again, which is what a restore is, moves it
// to the top rather than adding a copy, because the version is the content.
type Revision struct {
	Version string    `json:"version"`
	At      time.Time `json:"at"`
	By      string    `json:"by"`
}
