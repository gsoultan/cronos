// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// ReportSpeed is how long one report takes to open, block by block.

package advice

/*
ReportSpeed is how long one report takes to open, block by block, and what
the recommendations naming it would give back.

Blocks run one after another, so a report's time is about the sum of its
blocks'. P95MS adds each block's p95, which is an upper bound: the slow runs
of two blocks need not be the same open. PredictedMS takes off what each fix
is expected to save on the blocks it helps.
*/
type ReportSpeed struct {
	Report      string       `json:"report"`
	Project     string       `json:"project"`
	Days        int          `json:"days"`
	Opens       int64        `json:"opens"`
	P95MS       float64      `json:"p95Ms"`
	PredictedMS float64      `json:"predictedMs"`
	Blocks      []BlockSpeed `json:"blocks"`
	Fixes       []SpeedFix   `json:"fixes"`
}
