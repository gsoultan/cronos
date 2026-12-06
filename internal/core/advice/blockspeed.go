// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// BlockSpeed is one block's part in how long a report takes to open.

package advice

// BlockSpeed is one block's queries over the window: how often they ran,
// their p95, and the fixes that name them, by recommendation id.
type BlockSpeed struct {
	Block string  `json:"block"`
	Runs  int64   `json:"runs"`
	P95MS float64 `json:"p95Ms"`
	// PredictedMS is the p95 once its best fix is made, where one is.
	PredictedMS float64  `json:"predictedMs"`
	Fixes       []string `json:"fixes,omitempty"`
	statements  []string
}
