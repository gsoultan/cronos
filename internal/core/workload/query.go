// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Query is one statement's cost over a window, as the performance pages show it.

package workload

// Query is one statement's cost over a window, summed across its hours.
type Query struct {
	Fingerprint string   `json:"fingerprint"`
	Project     string   `json:"project"`
	Source      string   `json:"source"`
	Driver      string   `json:"driver"`
	SQL         string   `json:"sql"`
	Reports     []string `json:"reports"`
	Origins     []Origin `json:"origins"`
	Runs        int64    `json:"runs"`
	Failures    int64    `json:"failures"`
	Timeouts    int64    `json:"timeouts"`
	Capped      int64    `json:"capped"`
	TotalMS     float64  `json:"totalMs"`
	MeanMS      float64  `json:"meanMs"`
	P50MS       float64  `json:"p50Ms"`
	P95MS       float64  `json:"p95Ms"`
	MaxMS       float64  `json:"maxMs"`
	// RowsPerRun is the average number of rows a run returned.
	RowsPerRun float64 `json:"rowsPerRun"`
}
