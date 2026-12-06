// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// TablePlan is one table's part of a move.

package move

import "github.com/gsoultan/cronos/internal/core/tables"

// TablePlan is one table's part of a move: where it is, where it goes, and
// how the target keeps it.
type TablePlan struct {
	// Source is the table as the datasets name it; Target is the target's
	// name for it, without the source's default schema.
	Source string        `json:"source"`
	Target string        `json:"target"`
	Table  tables.Table  `json:"table"`
	Stats  tables.Stats  `json:"stats"`
	Tuning tables.Tuning `json:"tuning"`
	// DDL is what Copy runs to create it, from Tuning as planned.
	DDL []string `json:"ddl"`
	// Exists is a table of that name already in the target. Copy then
	// writes into it rather than creating it.
	Exists   bool     `json:"exists"`
	Datasets []string `json:"datasets"`
	Problem  string   `json:"problem,omitempty"`
}
