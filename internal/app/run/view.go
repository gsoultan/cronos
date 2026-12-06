// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// View is a rendered report: what a viewer draws, and nothing about how.

package run

// View is a rendered report: what a viewer draws, and nothing about how.
type View struct {
	Title       string   `json:"title"`
	Description string   `json:"description,omitempty"`
	Filters     []Filter `json:"filters,omitempty"`
	Blocks      []Block  `json:"blocks"`
}
