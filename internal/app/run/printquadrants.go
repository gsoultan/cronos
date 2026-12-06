// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// printQuadrants draws a plot's two dividing lines and names its four boxes for paper.

package run

import "github.com/gsoultan/cronos/internal/core/document"

// printQuadrants draws the line across each scale, dashed, under the dots,
// and each box's name in its outer corner, muted, where the dots are least
// likely to be.
func printQuadrants(c *document.Chart, b Block) {
	q := b.Quadrants
	if q == nil || b.XAxis == nil || b.YAxis == nil {
		return
	}
	x := norm(q.X, b.XAxis.Min, b.XAxis.Max)
	y := 1 - norm(q.Y, b.YAxis.Min, b.YAxis.Max)
	lines := []document.Mark{
		{Kind: document.LineMark, Points: [][2]float64{{x, 0}, {x, 1}}, Tone: "neutral", Stroke: 0.7, Dash: true},
		{Kind: document.LineMark, Points: [][2]float64{{0, y}, {1, y}}, Tone: "neutral", Stroke: 0.7, Dash: true},
	}
	c.Marks = append(lines, c.Marks...)
	if len(q.Labels) != 4 {
		return
	}
	corners := []struct {
		x, y   float64
		anchor string
	}{{0.01, 0.04, document.StartAnchor}, {0.99, 0.04, document.EndAnchor},
		{0.01, 0.95, document.StartAnchor}, {0.99, 0.95, document.EndAnchor}}
	for i, at := range corners {
		c.Marks = append(c.Marks, text(at.x, at.y, q.Labels[i], "muted", at.anchor, true))
	}
}
