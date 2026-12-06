// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Fix is what to do about a finding: the statement, and what to know first.

package advice

// Fix is what to do about a finding.
type Fix struct {
	// SQL is the statement to run, for the database's own dialect. Empty when
	// the fix is a change to how a report or Cronos is set up.
	SQL string `json:"sql,omitempty"`
	// Script says SQL is a reviewed migration of several steps, never applied
	// in one go — a partition change.
	Script bool `json:"script,omitempty"`
	// Online says SQL is written to run without blocking the table's writers.
	Online bool `json:"online,omitempty"`
	// Notes are what to know before applying it: locks, caveats, the other
	// way to do it.
	Notes []string `json:"notes,omitempty"`
}
