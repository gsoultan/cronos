// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for clickhouse.go.

package query_test

import (
	"testing"

	"github.com/gsoultan/cronos/internal/core/query"
)

// Every grain a chart can ask for buckets on ClickHouse, with the week starting
// on Monday as it does on Postgres.
func TestClickHouseBucketsEveryGrain(t *testing.T) {
	d := query.ClickHouse{}
	for grain, want := range map[string]string{
		"day":     "toStartOfDay(o.at)",
		"week":    "toMonday(o.at)",
		"month":   "toStartOfMonth(o.at)",
		"quarter": "toStartOfQuarter(o.at)",
		"year":    "toStartOfYear(o.at)",
	} {
		got, err := d.Bucket(grain, "o.at")
		if err != nil || got != want {
			t.Errorf("%s: %q, %v — want %q", grain, got, err, want)
		}
	}
	if _, err := d.Bucket("fortnight", "o.at"); err == nil {
		t.Fatal("an unknown grain became SQL")
	}
	if d.At(3) != "?" {
		t.Fatalf("argument 3 is %q", d.At(3))
	}
}
