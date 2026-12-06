// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Node is one step of a query plan, in terms every database's plan maps onto.

package workload

// Node is one step of a query plan, as any database's plan maps onto it.
//
// A flat list in plan order with a depth, rather than a tree: every rule asks
// "is there a step that…", and a list answers that without a walk.
type Node struct {
	Depth int    `json:"depth"`
	Op    string `json:"op"`
	// Table and Index are what the step reads, where it reads one.
	Table string `json:"table,omitempty"`
	Index string `json:"index,omitempty"`
	// Full says the step reads every row of Table: a sequential scan, a
	// MySQL access type of ALL, a SQLite SCAN, a ClickHouse read that
	// selected every granule.
	Full bool `json:"full,omitempty"`
	// Rows is the planner's estimate of the rows the step produces; Examined
	// what it expects to read to produce them, where the database says.
	Rows     float64 `json:"rows,omitempty"`
	Examined float64 `json:"examined,omitempty"`
	Cost     float64 `json:"cost,omitempty"`
	// Condition is the step's filter or index condition, normalized like a
	// statement so no value survives.
	Condition string `json:"condition,omitempty"`
	// Columns are the columns Condition compares, best effort, in order.
	Columns []string `json:"columns,omitempty"`
	// Parts and Granules are ClickHouse's: of how many, how many were read.
	PartsRead     int64 `json:"partsRead,omitempty"`
	PartsTotal    int64 `json:"partsTotal,omitempty"`
	GranulesRead  int64 `json:"granulesRead,omitempty"`
	GranulesTotal int64 `json:"granulesTotal,omitempty"`
	// KeyUsed names the ClickHouse index kinds that pruned anything:
	// "partition", "primary", "skip".
	KeyUsed []string `json:"keyUsed,omitempty"`
}
