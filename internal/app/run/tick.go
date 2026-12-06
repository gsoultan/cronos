// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tick is one labelled position on an axis.

package run

// Tick is one labelled position on an axis.
type Tick struct {
	// At is where the tick sits, 0 at Min and 1 at Max.
	At float64 `json:"at"`
	// Label is already formatted.
	Label string `json:"label"`
}
