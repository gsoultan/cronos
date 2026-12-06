// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Saving is the time a recommendation should give back each week.

package advice

// Saving is the time a recommendation should give back each week: the runs a
// week times how much faster each should be at its 95th percentile.
type Saving struct {
	RunsPerWeek float64 `json:"runsPerWeek"`
	P95MS       float64 `json:"p95Ms"`
	PredictedMS float64 `json:"predictedMs"`
	MSPerWeek   float64 `json:"msPerWeek"`
	// Estimated says PredictedMS is a heuristic, not a measurement.
	Estimated bool `json:"estimated"`
}

// add folds another statement's saving into s: the runs and the time add,
// and the percentiles are the larger of the two.
func (s *Saving) add(o Saving) {
	s.RunsPerWeek += o.RunsPerWeek
	s.MSPerWeek += o.MSPerWeek
	s.P95MS = max(s.P95MS, o.P95MS)
	s.PredictedMS = max(s.PredictedMS, o.PredictedMS)
	s.Estimated = s.Estimated || o.Estimated
}
