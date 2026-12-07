// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Check is what the last look at the feed found.

package update

import (
	"time"

	"github.com/gsoultan/cronos/internal/core/release"
)

/*
Check is the answer to "is there a newer cronos", as of At.

Offer is nil when there is nothing newer, or nothing newer that carries its
proof. Refused is set when the newest release's signature did not verify:
that is not "up to date", it is a release somebody should look at, and the page
says so rather than offering it or hiding it.
*/
type Check struct {
	At      time.Time        `json:"at"`
	Running string           `json:"running"`
	Offer   *release.Release `json:"offer,omitempty"`
	Step    release.Step     `json:"step,omitempty"`
	// Verified is true when Offer's signature was checked and holds.
	Verified bool `json:"verified"`
	// Refused says why the newest release was not offered.
	Refused string `json:"refused,omitempty"`
	// Failed says why the feed could not be read at all.
	Failed string `json:"failed,omitempty"`
}
