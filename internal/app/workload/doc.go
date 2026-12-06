// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Package documentation for the workload use cases.

// Package workload times the queries reports run and answers what they cost.
//
// Three parts. Timed wraps an executor and turns each query into a sample when
// its rows are closed. Recorder rolls samples up by the hour in memory, bounded,
// and flushes them to the store every minute. Service reads the rollups back
// for the performance pages, deciding first who may see which projects.
//
// Recording is per query and never per row: the counting wrapper adds one
// integer increment to Next and allocates nothing while rows stream, which
// BenchmarkTimedRows holds at a million rows.
package workload
