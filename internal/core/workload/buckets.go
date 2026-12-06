// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Buckets are the latency bounds a rollup counts runs into.

package workload

import "time"

/*
Bounds are the upper edges of the latency buckets, in milliseconds; a last,
unbounded bucket follows them.

Buckets rather than every duration, because a percentile over a week has to
be computable from rollups that were summed, and a sum of histograms is a
histogram while a sum of medians is nothing. The edges sit where the
decisions do: under 100ms nobody notices, 1s is where a dashboard feels slow,
30s is the default statement timeout.
*/
var Bounds = [...]float64{5, 10, 25, 50, 100, 250, 500, 1000, 2500, 5000, 10000, 30000, 60000}

// NBuckets is how many buckets a rollup holds: one per bound and one above.
const NBuckets = len(Bounds) + 1

// Bucket is the bucket a duration falls in.
func Bucket(d time.Duration) int {
	ms := float64(d) / float64(time.Millisecond)
	for i, b := range Bounds {
		if ms <= b {
			return i
		}
	}
	return len(Bounds)
}
