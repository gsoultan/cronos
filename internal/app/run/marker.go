// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Marker is one point on a map — a dot, a bubble, a member of a cluster, or a
// contribution to a density field, depending on which layers asked for it.

package run

// Marker is one point on a map — a dot, a bubble, a member of a cluster, or a
// contribution to a density field, depending on which layers asked for it.
type Marker struct {
	Label     string  `json:"label"`
	X         float64 `json:"x"`
	Y         float64 `json:"y"`
	Value     float64 `json:"value"`
	Formatted string  `json:"formatted"`
	// Weight is the value scaled to 0..1 across the map, which is what a
	// bubble's radius and a heat layer's intensity both read. Computed here
	// because it needs every row, and a viewer streaming them would not have
	// the maximum until it had drawn most of them.
	Weight float64 `json:"weight"`
	// Size is the bubble measure, already formatted, when one is set.
	Size string `json:"size,omitempty"`
	// Slot is the colour of the marker's category, when the block colours by
	// one — see GeoMap.Keys.
	Slot int `json:"slot,omitempty"`
	// Frames are the mark in each period of a timed map it had rows in; the
	// fields above are every period together.
	Frames Frames `json:"frames,omitempty"`
}

// A marker's colour is its category's or nothing. A map never colours points
// by value as well as by size: every ramped layer already spends colour on
// magnitude, and a second encoding competing for the same channel is what
// makes a choropleth with coloured dots on it unreadable — which is why
// definition.Block.validateMapSeries refuses a category beside one.
