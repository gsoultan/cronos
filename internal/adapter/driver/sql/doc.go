// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Package documentation for sql.

// Package sql executes plans through database/sql.
//
// One adapter for every SQL source. The differences between engines are a
// driver name and a query.Dialect, both of which are configuration — so
// Postgres, MySQL, SQLite and DuckDB do not each need an implementation of
// the same twelve lines.
package sql
