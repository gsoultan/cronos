// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tuning is how the target database should keep a copied table.

package tables

// Tuning is how the target database should keep a copied table: a decision
// Tune proposes and a person may change before anything is created.
type Tuning struct {
	// Key is the primary key, or ClickHouse's ORDER BY when rows are
	// replaced: it is what identifies a row.
	Key []string `json:"key,omitempty"`
	// Sort is ClickHouse's ORDER BY for a table that is only appended to —
	// the order its parts are stored in, and the one thing that makes a
	// filter skip data there.
	Sort []string `json:"sort,omitempty"`
	// Partition is a date column the table is split by the month of.
	Partition string `json:"partition,omitempty"`
	// Version names the column that says which copy of a changed row is the
	// latest. Set, the table is one whose rows change: ClickHouse keeps it as
	// a ReplacingMergeTree read with FINAL, and every target is written to by
	// upsert.
	Version string `json:"version,omitempty"`
	// Compact are text columns with few enough distinct values to store as a
	// dictionary: ClickHouse's LowCardinality.
	Compact []string `json:"compact,omitempty"`
	Indexes []Index  `json:"indexes,omitempty"`
	// Order is how the copy reads the source, so a block-range index finds
	// the table laid out in its order.
	Order []string `json:"order,omitempty"`
}

// Updates reports whether rows of this table change in place.
func (t Tuning) Updates() bool { return t.Version != "" }
