// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Package documentation for explain.

// Package explain reads a slow statement's plan and its tables from the
// database that ran it, in each database's own words, and maps both onto
// workload.Node and workload.Table.
//
// Read-only, always. Every statement here is an EXPLAIN that plans without
// executing, or a read of the database's own catalogue. Nothing runs ANALYZE,
// nothing runs the query a second time, and nothing writes: a reporting tool
// that changed somebody's warehouse because it was curious about a plan would
// be the incident this feature is meant to prevent.
//
// Every condition a plan returns is normalized on the way out, because a
// database prints the values it planned with — "region = 'EMEA'" — and a
// stored plan must hold none of them.
package explain
