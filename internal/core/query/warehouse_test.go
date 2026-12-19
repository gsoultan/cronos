// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for bigquery.go and snowflake.go.

package query_test

import (
	"testing"

	"github.com/gsoultan/cronos/internal/core/query"
)

// Every grain buckets on BigQuery, over DATE() so a timestamp and a date read
// the same, with the week starting on Monday.
func TestBigQueryBucketsEveryGrain(t *testing.T) {
	d := query.BigQuery{}
	for grain, want := range map[string]string{
		"day":     "DATE(o.at)",
		"week":    "DATE_TRUNC(DATE(o.at), ISOWEEK)",
		"month":   "DATE_TRUNC(DATE(o.at), MONTH)",
		"quarter": "DATE_TRUNC(DATE(o.at), QUARTER)",
		"year":    "DATE_TRUNC(DATE(o.at), YEAR)",
	} {
		got, err := d.Bucket(grain, "o.at")
		if err != nil || got != want {
			t.Errorf("%s: %q, %v — want %q", grain, got, err, want)
		}
	}
	dialectBasics(t, d)
}

// Every grain buckets on Snowflake, and a week starts on Monday whatever the
// account's WEEK_START says.
func TestSnowflakeBucketsEveryGrain(t *testing.T) {
	d := query.Snowflake{}
	for grain, want := range map[string]string{
		"day":     "DATE_TRUNC('DAY', o.at)",
		"week":    "DATEADD('DAY', 1 - DAYOFWEEKISO(o.at), DATE_TRUNC('DAY', o.at))",
		"month":   "DATE_TRUNC('MONTH', o.at)",
		"quarter": "DATE_TRUNC('QUARTER', o.at)",
		"year":    "DATE_TRUNC('YEAR', o.at)",
	} {
		got, err := d.Bucket(grain, "o.at")
		if err != nil || got != want {
			t.Errorf("%s: %q, %v — want %q", grain, got, err, want)
		}
	}
	dialectBasics(t, d)
}

func dialectBasics(t *testing.T, d query.Dialect) {
	t.Helper()
	if _, err := d.Bucket("fortnight", "o.at"); err == nil {
		t.Fatal("an unknown grain became SQL")
	}
	if d.At(3) != "?" {
		t.Fatalf("argument 3 is %q", d.At(3))
	}
	if pre, post := d.Limit(10); pre != "" || post != "\nLIMIT 10" {
		t.Fatalf("limit is %q … %q", pre, post)
	}
	if d.Ln("x") != "LN(x)" {
		t.Fatalf("ln is %q", d.Ln("x"))
	}
}
