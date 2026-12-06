// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Stats are what the source's data says about a table.

package tables

import "time"

// Stats are what the source's data says about a table: enough to choose an
// index by, gathered by one bounded query per column that might need one.
type Stats struct {
	Rows int64 `json:"rows"`
	// Distinct counts values per candidate column. A column not here was not
	// measured, which Tune treats as unknown rather than as one value.
	Distinct map[string]int64 `json:"distinct,omitempty"`
	// Longest is the longest value, in characters, of each text column a key
	// or an index will hold — MySQL and SQL Server cap how long one can be.
	Longest map[string]int `json:"longest,omitempty"`
	// Earliest and Latest bound the partition column, when there is one.
	Earliest time.Time `json:"earliest,omitzero"`
	Latest   time.Time `json:"latest,omitzero"`
}
