// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Package tables describes a table being copied to another database, and how
// that database should keep it.

/*
Package tables describes a table being copied to another database, and how
that database should keep it.

A Table is the shape read from the source: columns in portable kinds and a
key. A Tuning is the decision about the target: which indexes, what sort key
and partition, whether rows are replaced in place. Tune makes that decision
from evidence — what the reports' statements do with each column, how many
rows there are, how many distinct values each candidate holds — and Create
and Insert write it in the target's own DDL.

Nothing here talks to a database. The adapter that copies reads the source
into a Table and Stats and executes what this package writes.
*/
package tables
