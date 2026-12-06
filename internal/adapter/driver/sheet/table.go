// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Table is a tab read as a typed table.

package sheet

// Table is a tab read as a table: named columns, one type each, and rows whose
// cells are already that type — int64, float64, bool, time.Time or string, or
// nil where the sheet was empty.
type Table struct {
	Name    string
	Columns []Column
	Rows    [][]any
}
