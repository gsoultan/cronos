// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Package move moves a project's reports from one datasource to another, of
// another vendor, in place.

/*
Package move moves a project's reports from one datasource to another — from
Postgres to ClickHouse, from SQL Server to MySQL — without making new ones.

A report reads datasets, and a dataset names a source and holds SQL. So a
move is, per dataset, a new source reference and the same SQL spelled the
target's way (package translate), plus the tables that SQL reads copied into
the target and kept there the way the target reads fastest (package tables).

It happens in steps a person can watch and stop:

  - Plan proposes everything and changes nothing: each dataset's translated
    SQL and what to check in it, and each table's key, indexes and DDL.
  - Copy creates one table in the target and streams its rows across.
  - Compare renders a report both ways and says block by block whether the
    numbers agree.
  - Move publishes the datasets reading the new source, every one or none,
    after proving each affected report renders there.
  - Undo publishes the versions the move replaced.

The reports themselves are never edited: they name datasets, and a dataset
that now reads the new source is all a report needs.
*/
package move
