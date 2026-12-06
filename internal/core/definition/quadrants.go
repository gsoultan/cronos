// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Quadrants split a scatter or a bubble chart into four named boxes.

package definition

import "fmt"

// Quadrants split a scatter or a bubble chart into four boxes by a line
// across each axis: value against effort, growth against margin — the
// two-by-two every portfolio review draws. Where a line falls is a fixed
// figure, in its axis's units, or the average of the dots where none is
// given, so it moves with the filters.
type Quadrants struct {
	X *float64 `json:"x,omitempty" yaml:"x,omitempty"`
	Y *float64 `json:"y,omitempty" yaml:"y,omitempty"`
	// Labels name the boxes in reading order: top left, top right, bottom
	// left, bottom right. Empty names none.
	Labels []string `json:"labels,omitempty" yaml:"labels,omitempty"`
}

// validateQuadrants checks quadrants: on a plot alone, and four names or none.
func (b Block) validateQuadrants(output string, i int) error {
	q := b.Quadrants
	switch {
	case q == nil:
		return nil
	case !b.Chart.Plots():
		return fmt.Errorf("%w: %s chart %d sets quadrants, which split a scatter or a bubble "+
			"chart and a %s chart has no second scale to split", ErrInvalid, output, i, b.Chart)
	case len(q.Labels) != 0 && len(q.Labels) != 4:
		return fmt.Errorf("%w: %s chart %d names %d quadrants — want four, top left, top right, "+
			"bottom left and bottom right, or none", ErrInvalid, output, i, len(q.Labels))
	}
	return nil
}
