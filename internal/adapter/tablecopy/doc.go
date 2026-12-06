// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Package tablecopy reads a table's shape and data from one database and
// writes them into another.

/*
Package tablecopy reads a table's shape and data from one database and writes
them into another, so the reports moved to a new source find their tables
there.

Describe reads the source's catalogue into a tables.Table; Measure gathers
the few numbers tables.Tune decides indexes by; Copy streams the rows across
in batches, so a table of any size is held a batch at a time and never whole
— the data plane's rule, kept here too.
*/
package tablecopy
