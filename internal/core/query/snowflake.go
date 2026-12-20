// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Snowflake marks arguments with `?` and truncates dates with DATE_TRUNC.

package query

import "fmt"

/*
Snowflake marks arguments with `?` and truncates dates with DATE_TRUNC.

The `?` is a bind variable; the driver sends each value apart from the SQL.

A week is worked out rather than truncated. DATE_TRUNC('WEEK', …) starts the
week on whatever day the account's WEEK_START parameter says, which is a
setting somebody else controls, and the same report would bucket differently
on two accounts. Stepping back to the ISO day-of-week's Monday gives the weeks
Postgres gives, whatever the account says.
*/
type Snowflake struct{}

func (Snowflake) At(int) string { return "?" }

func (Snowflake) Bucket(grain, expr string) (string, error) {
	part, ok := snowflakeParts[grain]
	if !ok {
		return "", unsupportedGrain("snowflake", grain)
	}
	if grain == "week" {
		return fmt.Sprintf("DATEADD('DAY', 1 - DAYOFWEEKISO(%[1]s), DATE_TRUNC('DAY', %[1]s))", expr), nil
	}
	// Matched against the table below before it reaches the statement.
	return fmt.Sprintf("DATE_TRUNC('%s', %s)", part, expr), nil
}

var snowflakeParts = map[string]string{
	"day": "DAY", "week": "WEEK", "month": "MONTH", "quarter": "QUARTER", "year": "YEAR",
}

// Limit is a trailing clause here.
func (Snowflake) Limit(n int) (string, string) {
	return "", fmt.Sprintf("\nLIMIT %d", n)
}

// Ln is LN.
func (Snowflake) Ln(expr string) string { return "LN(" + expr + ")" }
