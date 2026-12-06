// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Table is what a database says about one table a plan read: size, keys, indexes.

package workload

import "time"

// Table is what a database says about one table a plan read.
type Table struct {
	Schema string `json:"schema,omitempty"`
	Name   string `json:"name"`
	Rows   int64  `json:"rows"`
	Bytes  int64  `json:"bytes,omitempty"`
	// Engine is ClickHouse's table engine or MySQL's storage engine.
	Engine string `json:"engine,omitempty"`
	// SortKey, PrimaryKey and PartitionKey are as the database spells them.
	SortKey      string  `json:"sortKey,omitempty"`
	PrimaryKey   string  `json:"primaryKey,omitempty"`
	PartitionKey string  `json:"partitionKey,omitempty"`
	Partitions   int64   `json:"partitions,omitempty"`
	Parts        int64   `json:"parts,omitempty"`
	Indexes      []Index `json:"indexes,omitempty"`
	// Columns are the table's columns, for rules that need a type.
	Columns []Column `json:"columns,omitempty"`
	// Analyzed is when statistics were last gathered, where the database
	// keeps that.
	Analyzed *time.Time `json:"analyzed,omitempty"`
	// Changed is how many rows were written since Analyzed, where the
	// database counts that (Postgres), for how fast the table changes.
	Changed *int64 `json:"changed,omitempty"`
	// Written is when rows were last written, where the database says (MySQL).
	Written *time.Time `json:"written,omitempty"`
}
