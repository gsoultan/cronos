// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for how values some drivers return in their own types are rendered.

package run

import (
	"testing"
	"time"
)

// decimal stands for DuckDB's Decimal, which a Go build without cgo cannot
// import: what matters is that it is a number only through Float64.
type driverDecimal struct{ v float64 }

func (d driverDecimal) Float64() float64 { return d.v }
func (d driverDecimal) String() string   { return "decimal" }

/*
A DATE from Postgres or DuckDB is a time.Time, and a table printed it whole.

Found by the row-level security sample run on each database: every date column
in every table read "2026-10-07 00:00:00 +0000 UTC" on Postgres and DuckDB, and
"2026-10-07" on SQLite, whose dates are text.
*/
func TestADateColumnReadsAsItsDay(t *testing.T) {
	day := time.Date(2026, 10, 7, 0, 0, 0, 0, time.UTC)
	if got := cell(day); got != "2026-10-07" {
		t.Errorf("a date reads %q", got)
	}
	at := time.Date(2026, 10, 7, 14, 30, 5, 0, time.UTC)
	if got := cell(at); got != "2026-10-07 14:30:05" {
		t.Errorf("a timestamp reads %q", got)
	}
}

/*
A driver's own decimal type is a number.

DuckDB returns DECIMAL as its Decimal type, which was neither a float nor text
to number(): a SUM of a money column rendered as an em dash on a stat tile and
as zero in a chart.
*/
func TestADriversOwnDecimalIsANumber(t *testing.T) {
	n, ok := number(driverDecimal{12515.53})
	if !ok || n != 12515.53 {
		t.Fatalf("number read %v, %v", n, ok)
	}
	if got := cell(driverDecimal{93.8}); got != "93.80" {
		t.Errorf("a table cell reads %q", got)
	}
}
