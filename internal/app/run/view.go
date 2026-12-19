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
	// Live is how many seconds a view left open waits before running the
	// report again, so a dashboard on a screen follows its sources.
	Live int `json:"live"`
	// Colors are the report's own series colours, when it sets them.
	Colors []string `json:"colors,omitempty"`

	// The view as JSON and its tag, once encoded; see encode.
	body []byte
	tag  string
}
