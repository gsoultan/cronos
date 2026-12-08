// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// printViolins draws a violin chart's shapes for paper.

package run

import "github.com/gsoultan/cronos/internal/core/document"

// printViolins draws a violin chart as the screen does: for each category a
// density mirrored about the middle of its column, standing on the scale
// down the left, washed and edged, with its middle half a firm bar and its
// median a white dot on it, the bar in ink as on screen — every violin at one width, its widest point
// the widest any reaches.
func printViolins(c *document.Chart, b Block) {
	if len(b.Spreads) == 0 || b.YAxis == nil {
		return
	}
	y := func(v float64) float64 { return 1 - norm(v, b.YAxis.Min, b.YAxis.Max) }
	n := len(b.Spreads)
	half := minOf(0.4/float64(n), 0.09)
	var labels []string
	for i, s := range b.Spreads {
		mid := middle(i, n)
		if outline := violinOutline(s.Curve, mid, half); len(outline) > 0 {
			c.Marks = append(c.Marks,
				document.Mark{Kind: document.PolyMark, Tone: "series-1-wash", Points: outline},
				stroke(0.8, "series-1", append(outline, outline[0])...))
		}
		c.Marks = append(c.Marks,
			stroke(3, "ink", [2]float64{mid, y(s.Q1)}, [2]float64{mid, y(s.Q3)}),
			document.Mark{Kind: document.DotMark, X: mid, Y: y(s.Median), W: 0.006, Tone: "paper"})
		labels = append(labels, s.Label)
	}
	c.Ticks = ticksOf(b.YAxis)
	if n > 1 || labels[0] != "" {
		c.XTicks = categories(labels)
	}
}

// violinOutline is a curve read from the scale's foot to its top, mirrored
// about mid: up the right side and back down the left, only where it has
// any thickness.
func violinOutline(curve []float64, mid, half float64) [][2]float64 {
	steps := len(curve)
	if steps < 2 {
		return nil
	}
	var right [][2]float64
	for k, v := range curve {
		if v > 0.002 {
			right = append(right, [2]float64{mid + half*v, 1 - float64(k)/float64(steps-1)})
		}
	}
	if len(right) < 2 {
		return nil
	}
	right = smoothed(right)
	out := make([][2]float64, 0, 2*len(right))
	out = append(out, right...)
	for k := len(right) - 1; k >= 0; k-- {
		out = append(out, [2]float64{2*mid - right[k][0], right[k][1]})
	}
	return out
}
