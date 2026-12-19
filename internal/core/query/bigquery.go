// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// BigQuery marks arguments with `?` and truncates dates with DATE_TRUNC.

package query

import "fmt"

/*
BigQuery marks arguments with `?` and truncates dates with DATE_TRUNC.

The `?` is a positional query parameter, which BigQuery's standard SQL takes
as it is written; the driver sends each value as a parameter of the job and
never as statement text.

A bucket is DATE_TRUNC over DATE(expr). DATE accepts a DATE, a DATETIME and a
TIMESTAMP, so one spelling covers every column a date field can be, and
DATE_TRUNC is then only ever asked about a DATE. A TIMESTAMP is taken as UTC,
which is BigQuery's own default. A week is ISOWEEK, which starts on Monday as
it does on Postgres; BigQuery's plain WEEK starts on Sunday.
*/
type BigQuery struct{}

func (BigQuery) At(int) string { return "?" }

func (BigQuery) Bucket(grain, expr string) (string, error) {
	part, ok := bigQueryParts[grain]
	if !ok {
		return "", unsupportedGrain("bigquery", grain)
	}
	if grain == "day" {
		return fmt.Sprintf("DATE(%s)", expr), nil
	}
	// Matched against the table below before it reaches the statement, so a
	// definition value can only ever become one of these names.
	return fmt.Sprintf("DATE_TRUNC(DATE(%s), %s)", expr, part), nil
}

var bigQueryParts = map[string]string{
	"day": "DAY", "week": "ISOWEEK", "month": "MONTH", "quarter": "QUARTER", "year": "YEAR",
}

// Limit is a trailing clause here.
func (BigQuery) Limit(n int) (string, string) {
	return "", fmt.Sprintf("\nLIMIT %d", n)
}

// Ln is LN.
func (BigQuery) Ln(expr string) string { return "LN(" + expr + ")" }
