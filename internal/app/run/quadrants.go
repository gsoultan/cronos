// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Quadrants is where a plot's two dividing lines fall, and what the four boxes are called.

package run

import "github.com/gsoultan/cronos/internal/core/definition"

// Quadrants is a plot split into four boxes: the line across the horizontal
// scale at X and across the vertical at Y, each figure written in its
// measure's format, and the boxes' names in reading order.
type Quadrants struct {
	X      float64  `json:"x"`
	Y      float64  `json:"y"`
	XSaid  string   `json:"xSaid"`
	YSaid  string   `json:"ySaid"`
	Labels []string `json:"labels,omitempty"`
}

// quadrantsOf places the lines — where the block fixed them, or at the
// average of the dots — and widens the scales to reach a fixed one that
// falls outside them.
func (b *Block) quadrantsOf(q *definition.Quadrants) {
	if q == nil || len(b.Points) == 0 {
		return
	}
	xs, ys := make([]float64, len(b.Points)), make([]float64, len(b.Points))
	for i, p := range b.Points {
		xs[i], ys[i] = p.X, p.Y
	}
	out := &Quadrants{X: mean(xs), Y: mean(ys), Labels: q.Labels}
	if q.X != nil {
		out.X = *q.X
	}
	if q.Y != nil {
		out.Y = *q.Y
	}
	out.XSaid, out.YSaid = compact(out.X), compact(out.Y)
	if out.X < b.XAxis.Min || out.X > b.XAxis.Max {
		x := axis(append(xs, out.X))
		b.XAxis = &x
	}
	if out.Y < b.YAxis.Min || out.Y > b.YAxis.Max {
		y := axis(append(ys, out.Y))
		b.YAxis = &y
	}
	b.Quadrants = out
}

func mean(values []float64) float64 {
	sum := 0.0
	for _, v := range values {
		sum += v
	}
	return sum / float64(max(len(values), 1))
}
