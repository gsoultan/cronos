// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// DimensionRef points a block at something to group by.

package definition

// DimensionRef points a block at something to group by.
type DimensionRef struct {
	Field string `json:"field" yaml:"field"`
	// Grain buckets a date: day, week, month, quarter, year.
	Grain string `json:"grain,omitempty" yaml:"grain,omitempty"`
}
