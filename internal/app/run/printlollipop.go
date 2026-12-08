// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// printLollipops draws a lollipop chart's stems and dots for paper.

package run

import "github.com/gsoultan/cronos/internal/core/document"

// printLollipops draws a lollipop chart as the screen does: each category
// named on the left, a stem from nothing to its value and a dot on the end,
// one lane a series, and the figure past the dot while there is one series.
func printLollipops(c *document.Chart, b Block) {
	groups := b.Groups
	if len(groups) == 0 {
		groups = []Group{{Label: b.Title, Bars: b.Series}}
	}
	if len(groups[0].Bars) == 0 {
		return
	}
	var values []float64
	for _, g := range groups {
		for _, v := range g.Bars {
			values = append(values, v.Value)
		}
	}
	x := barScale(values, nameColumn(labelsOf(groups[0].Bars)))
	buckets, lanes := len(groups[0].Bars), len(groups)
	slot := 1.0 / float64(buckets)
	c.Height = rowsHeight(buckets, 3.5*float64(lanes)+3.5)
	r := 0.005
	if lanes > 1 {
		r = 0.004
	}
	for i, bucket := range groups[0].Bars {
		top := float64(i)*slot + slot*0.15
		lane := slot * 0.7 / float64(lanes)
		c.Marks = append(c.Marks, name(bucket.Label, top+slot*0.35))
		for j, g := range groups {
			v := g.Bars[i]
			y := top + (float64(j)+0.5)*lane
			c.Marks = append(c.Marks,
				document.Mark{Kind: document.LineMark, Tone: tone(g.Slot), Stroke: 1.2,
					Points: [][2]float64{{x(0), y}, {x(v.Value), y}}},
				document.Mark{Kind: document.DotMark, X: x(v.Value), Y: y, W: r, Tone: tone(g.Slot),
					Label: bucket.Label, Value: v.Formatted})
			if lanes == 1 {
				past := func(v float64) float64 { return x(v) + r }
				if v.Value < 0 {
					past = func(v float64) float64 { return x(v) - r }
				}
				c.Marks = append(c.Marks, valueAt(past, v.Value, v.Formatted, y))
			}
		}
	}
	zeroLine(c, x, values)
	c.Keys = keysOf(groups)
}
