// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Status is what Platform › Updates shows.

package update

import "github.com/gsoultan/cronos/internal/core/release"

// Status is the running version, the last check, the policy and the history.
type Status struct {
	Running string         `json:"running"`
	Check   Check          `json:"check"`
	Policy  release.Policy `json:"policy"`
	History []Event        `json:"history"`
	// CanInstall is false where this server can only check: no store to
	// coordinate through, or updates turned off.
	CanInstall bool `json:"canInstall"`
	// Rollout is the last update started, running or ended.
	Rollout *Rollout `json:"rollout,omitempty"`
	// Servers are those that reported in recently.
	Servers []Instance `json:"servers"`
}
