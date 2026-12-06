// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// SpeedFix is a recommendation as a report's Speed tab names it.

package advice

// SpeedFix is a recommendation that helps a report, as the report names it.
type SpeedFix struct {
	ID       string   `json:"id"`
	Kind     Kind     `json:"kind"`
	Severity Severity `json:"severity"`
	Title    string   `json:"title"`
	// SavingMS is what it is expected to take off one open.
	SavingMS float64 `json:"savingMs"`
}
