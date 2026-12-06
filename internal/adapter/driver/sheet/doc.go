// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Package documentation for sheet.

/*
Package sheet turns a spreadsheet's tabs into tables a query engine can hold.

A spreadsheet is not a database. It has no types, no schema and no query
language: it has a grid of cells, a first row somebody filled with names, and
columns that hold numbers until the row where somebody typed "n/a". This
package is the one place that decides what such a grid means as a table — the
column names, and one type per column — so that every spreadsheet provider is
read the same way and a report does not change its answers because a sheet
moved from Google to a NAS.

The providers live below it (google/) and only fetch cells. Mounting the
result is the federation engine's job (driver/duckdb).
*/
package sheet
