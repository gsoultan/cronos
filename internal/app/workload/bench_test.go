// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Benchmarks the timed wrapper over a million streamed rows.

package workload_test

import (
	"context"
	"testing"

	appwl "github.com/gsoultan/cronos/internal/app/workload"
)

// BenchmarkTimedRows reads a million rows through the timed wrapper. The data
// plane's budget is zero allocations per row; b.ReportMetric names the number.
func BenchmarkTimedRows(b *testing.B) {
	const n = 1_000_000
	exec := appwl.Wrap(fakeExec{rows: n}, &sink{}, here, "pg", "postgres")
	p := plan()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rows, err := exec.Execute(context.Background(), p)
		if err != nil {
			b.Fatal(err)
		}
		for rows.Next() {
		}
		rows.Close()
	}
	b.StopTimer()
	allocs := testing.AllocsPerRun(1, func() {
		rows, _ := exec.Execute(context.Background(), p)
		for rows.Next() {
		}
		rows.Close()
	})
	b.ReportMetric(allocs/n, "allocs/row")
}
