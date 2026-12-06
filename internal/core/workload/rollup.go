// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Rollup is one hour of one statement's runs, summed.

package workload

import "time"

// Rollup is one hour of one statement's runs, summed.
//
// Every field adds, so two rollups of the same key merge by addition — which
// is what lets replicas and successive flushes write without coordinating.
// MaxMS is the exception and merges by maximum.
type Rollup struct {
	Key
	Runs     int64
	Failures int64
	Timeouts int64
	Capped   int64
	Rows     int64
	TotalMS  float64
	MaxMS    float64
	Buckets  [NBuckets]int64
}

// Add counts one sample into r.
func (r *Rollup) Add(s Sample) {
	ms := float64(s.Took) / float64(time.Millisecond)
	r.Runs++
	r.Rows += s.Rows
	r.TotalMS += ms
	if ms > r.MaxMS {
		r.MaxMS = ms
	}
	if s.Failed {
		r.Failures++
	}
	if s.TimedOut {
		r.Timeouts++
	}
	if s.Capped {
		r.Capped++
	}
	r.Buckets[Bucket(s.Took)]++
}

// Merge adds o into r. The keys are not compared: summing across keys is how
// a statement's week is read out of its hours.
func (r *Rollup) Merge(o Rollup) {
	r.Runs += o.Runs
	r.Failures += o.Failures
	r.Timeouts += o.Timeouts
	r.Capped += o.Capped
	r.Rows += o.Rows
	r.TotalMS += o.TotalMS
	if o.MaxMS > r.MaxMS {
		r.MaxMS = o.MaxMS
	}
	for i := range r.Buckets {
		r.Buckets[i] += o.Buckets[i]
	}
}

// Less takes o's counts out of r: what r holds that o, an earlier reading of
// the same hour, did not. MaxMS is left as it is, being no count.
func (r *Rollup) Less(o Rollup) {
	r.Runs -= o.Runs
	r.Failures -= o.Failures
	r.Timeouts -= o.Timeouts
	r.Capped -= o.Capped
	r.Rows -= o.Rows
	r.TotalMS -= o.TotalMS
	for i := range r.Buckets {
		r.Buckets[i] = max(r.Buckets[i]-o.Buckets[i], 0)
	}
}
