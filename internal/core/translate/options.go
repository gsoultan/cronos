// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Options are what a translation knows about the target beyond its dialect.

package translate

// Options are what a translation knows about the target beyond its dialect.
type Options struct {
	/*
		Final names the target tables whose rows are replaced rather than
		appended — ClickHouse's ReplacingMergeTree — so every read of one
		takes FINAL. Without it a report reads each changed row once per
		version that has not been merged away yet, and a total counts an
		order twice until a background merge happens to run.

		Matched without case and without a schema, as the table is named in
		the statement.
	*/
	Final []string
}
