// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Column is one column of a table: its name, type and distinct-value estimate.

package workload

// Column is one column of a table.
type Column struct {
	Name string `json:"name"`
	Type string `json:"type"`
	// Distinct is the planner's estimate of distinct values, where kept:
	// negative is a fraction of the rows, as Postgres stores it.
	Distinct float64 `json:"distinct,omitempty"`
}
