// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests that rollups sum, merge and answer percentiles.

package workload_test

import (
	"math"
	"testing"
	"time"

	"github.com/gsoultan/cronos/internal/core/workload"
)

func TestARollupAnswersPercentilesFromItsBuckets(t *testing.T) {
	var r workload.Rollup
	for i := 0; i < 90; i++ {
		r.Add(workload.Sample{Took: 40 * time.Millisecond, Rows: 10})
	}
	for i := 0; i < 10; i++ {
		r.Add(workload.Sample{Took: 4 * time.Second, Rows: 10, TimedOut: i == 0, Failed: i == 0})
	}
	if r.Runs != 100 || r.Rows != 1000 || r.Timeouts != 1 || r.Failures != 1 {
		t.Fatalf("counts: %+v", r)
	}
	if p50 := r.Quantile(0.5); p50 < 25 || p50 > 50 {
		t.Errorf("p50 = %.1fms, want within the 25–50ms bucket", p50)
	}
	if p95 := r.Quantile(0.95); p95 < 2500 || p95 > 4000 {
		t.Errorf("p95 = %.1fms, want within 2.5–4s", p95)
	}
	if math.Abs(r.MaxMS-4000) > 0.01 {
		t.Errorf("max = %.1f", r.MaxMS)
	}
}

func TestMergingTwoHoursIsTheSameAsCountingThemTogether(t *testing.T) {
	var a, b, all workload.Rollup
	for i := 1; i <= 50; i++ {
		s := workload.Sample{Took: time.Duration(i*20) * time.Millisecond, Rows: int64(i)}
		all.Add(s)
		if i%2 == 0 {
			a.Add(s)
		} else {
			b.Add(s)
		}
	}
	a.Merge(b)
	if a.Runs != all.Runs || a.Rows != all.Rows || a.Buckets != all.Buckets || a.MaxMS != all.MaxMS {
		t.Fatalf("merged %+v\n   all %+v", a, all)
	}
	if a.Quantile(0.95) != all.Quantile(0.95) {
		t.Fatal("a merged histogram answers a different p95")
	}
}

func TestSummarizeRanksByTotalTimeAndNamesTheReports(t *testing.T) {
	hour := time.Date(2026, 12, 6, 8, 0, 0, 0, time.UTC)
	slow := workload.Key{Project: "finance", Source: "pg", Fingerprint: "a", Report: "pnl", Hour: hour}
	fast := workload.Key{Project: "finance", Source: "pg", Fingerprint: "b", Report: "sales", Hour: hour}
	rs := []workload.Rollup{
		{Key: slow, Runs: 3, TotalMS: 9000, MaxMS: 4000},
		{Key: withReport(slow, "margin"), Runs: 1, TotalMS: 3000, MaxMS: 3000},
		{Key: fast, Runs: 100, TotalMS: 500, MaxMS: 20},
	}
	st := map[string]workload.Statement{
		workload.StatementID("finance", "pg", "a"): {SQL: "select ?", Driver: "postgres"},
	}
	out := workload.Summarize(rs, st)
	if len(out) != 2 || out[0].Fingerprint != "a" || out[0].Runs != 4 {
		t.Fatalf("summary: %+v", out)
	}
	if got := out[0].Reports; len(got) != 2 || got[0] != "margin" || got[1] != "pnl" {
		t.Fatalf("reports: %v", got)
	}
	if out[0].SQL != "select ?" || out[0].Driver != "postgres" {
		t.Fatalf("statement not joined: %+v", out[0])
	}
}

func withReport(k workload.Key, r string) workload.Key { k.Report = r; return k }
