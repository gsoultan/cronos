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
}
