// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Quantile reads a percentile out of a rollup's buckets.

package workload

/*
Quantile estimates the q-th quantile, in milliseconds, from r's buckets.

Linear within the bucket the quantile falls in, which is the standard reading
of a histogram and is wrong by at most the bucket's width. The last bucket has
no upper edge, so a quantile there answers the largest run seen — a true
upper bound rather than an invented one.
*/
func (r Rollup) Quantile(q float64) float64 {
	if r.Runs == 0 {
		return 0
	}
	rank := q * float64(r.Runs)
	var seen float64
	for i, n := range r.Buckets {
		if n == 0 {
			continue
		}
		if seen+float64(n) >= rank {
			if i == len(Bounds) {
				return r.MaxMS
			}
			lo := 0.0
			if i > 0 {
				lo = Bounds[i-1]
			}
			hi := min(Bounds[i], r.MaxMS)
			return lo + (hi-lo)*(rank-seen)/float64(n)
		}
		seen += float64(n)
	}
	return r.MaxMS
}

// MeanMS is the average run, in milliseconds.
func (r Rollup) MeanMS() float64 {
	if r.Runs == 0 {
		return 0
	}
	return r.TotalMS / float64(r.Runs)
}
