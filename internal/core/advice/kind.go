// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Kind says what sort of change a recommendation is.

package advice

// Kind says what sort of change a recommendation is.
type Kind string

const (
	// Index adds an index, or on ClickHouse a data-skipping index.
	Index Kind = "index"
	// Rewrite changes how a statement filters, so an index can be used.
	Rewrite Kind = "rewrite"
	// Statistics gathers the planner's statistics again.
	Statistics Kind = "statistics"
	// Partition splits a table, or changes how it is split.
	Partition Kind = "partition"
	// Limit is a query that times out or hits the row cap.
	Limit Kind = "limit"
	// Parts is a ClickHouse table holding too many parts.
	Parts Kind = "parts"
	// Stagger is schedules that start together on one database.
	Stagger Kind = "stagger"
	// Summary keeps a summary of a large table that reports read often.
	Summary Kind = "summary"
)
