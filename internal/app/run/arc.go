// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Arc is one flow, from somewhere to somewhere else.

package run

// Arc is one flow, from somewhere to somewhere else.
type Arc struct {
	Label     string  `json:"label"`
	X1        float64 `json:"x1"`
	Y1        float64 `json:"y1"`
	X2        float64 `json:"x2"`
	Y2        float64 `json:"y2"`
	Value     float64 `json:"value"`
	Formatted string  `json:"formatted"`
	// Weight scales the stroke, 0..1 across the map.
	Weight float64 `json:"weight"`
	// Slot is the colour of the flow's category, as Marker.Slot.
	Slot int `json:"slot,omitempty"`
	// Frames are the mark in each period of a timed map it had rows in; the
	// fields above are every period together.
	Frames Frames `json:"frames,omitempty"`
}
