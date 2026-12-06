// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// ClickHouse marks arguments with `?` and truncates dates with its own
// functions.

package query

import "fmt"

/*
ClickHouse marks arguments with `?` and truncates dates with its own functions.

The `?` is not interpolated. caduceus, the driver, turns each one into a query
parameter of the argument's type and sends its value apart from the SQL, so a
string never becomes statement text.

Truncation is toStartOf… rather than date_trunc. ClickHouse has a date_trunc,
but what it returns for a Date has changed between releases, and the toStartOf
functions are the ones every version since 2017 agrees on. A week starts on
Monday (toMonday), as it does on Postgres, so the same report bucketed weekly
gives the same weeks on both.
*/
type ClickHouse struct{}

func (ClickHouse) At(int) string { return "?" }

func (ClickHouse) Bucket(grain, expr string) (string, error) {
	fn, ok := clickHouseStarts[grain]
	if !ok {
		return "", unsupportedGrain("clickhouse", grain)
	}
	// Matched against the table below before it reaches the statement, so a
	// definition value can only ever become one of these five names.
	return fmt.Sprintf("%s(%s)", fn, expr), nil
}

var clickHouseStarts = map[string]string{
	"day":     "toStartOfDay",
	"week":    "toMonday",
	"month":   "toStartOfMonth",
	"quarter": "toStartOfQuarter",
	"year":    "toStartOfYear",
}

// Limit is a trailing clause here.
func (ClickHouse) Limit(n int) (string, string) {
	return "", fmt.Sprintf("\nLIMIT %d", n)
}

// Ln is log, which in ClickHouse is the natural logarithm.
func (ClickHouse) Ln(expr string) string { return "log(" + expr + ")" }
