// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Share is one project's part in a recommendation.

package advice

// Share is one project's part in a recommendation: which of its sources,
// statements and reports the change helps, and the time it gives back there.
type Share struct {
	Project    string   `json:"project"`
	Source     string   `json:"source"`
	Statements []string `json:"statements"`
	Reports    []string `json:"reports"`
	Saving     Saving   `json:"saving"`
	// Moves are this project's schedules a stagger would start later.
	Moves []Move `json:"moves,omitempty"`
}
