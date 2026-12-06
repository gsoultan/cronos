// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Index is one secondary index on a copied table.

package tables

// Index is one secondary index on a copied table.
type Index struct {
	Columns []string `json:"columns"`
	// Include are columns carried in the index's leaves so a query that sums
	// them never visits the table: SQL Server's INCLUDE.
	Include []string `json:"include,omitempty"`
	// Method is how the index is built where the target offers a choice:
	// "brin" for a Postgres block-range index, "bloom_filter" or "minmax" for
	// a ClickHouse skipping index, "columnstore" for SQL Server's. Empty is
	// the target's ordinary index.
	Method string `json:"method,omitempty"`
	// Why says, for a person reviewing it, which reports' use put it there.
	Why string `json:"why"`
}
