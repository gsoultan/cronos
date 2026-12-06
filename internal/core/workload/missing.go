// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Missing is an index the database itself says a plan lacked.

package workload

// Missing is an index the database itself suggests — SQL Server's missing
// index hints. Kept as evidence, never applied as given.
type Missing struct {
	Table      string   `json:"table"`
	Equality   []string `json:"equality,omitempty"`
	Inequality []string `json:"inequality,omitempty"`
	Include    []string `json:"include,omitempty"`
	Impact     float64  `json:"impact,omitempty"`
}
