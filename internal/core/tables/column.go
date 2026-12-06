// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Column is one column of a table being copied.

package tables

// Column is one column of a table being copied.
type Column struct {
	Name string `json:"name"`
	Kind Kind   `json:"kind"`
	// Precision and Scale are a decimal's; zero when the source left them
	// open.
	Precision int  `json:"precision,omitempty"`
	Scale     int  `json:"scale,omitempty"`
	Nullable  bool `json:"nullable"`
	// Source is the type the source declared, for a person to read.
	Source string `json:"source,omitempty"`
}
