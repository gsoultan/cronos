// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// printBump draws a bump chart's lines and places for paper.

package run

import (
	"fmt"

	"github.com/gsoultan/cronos/internal/core/document"
)

// printBump draws a bump chart as the screen does: a line a series through
// its place in each bucket, first at the top, a dot at each place with the
// place in it, and the series named at both ends.
func printBump(c *document.Chart, b Block) {
	if len(b.Groups) == 0 || len(b.Groups[0].Bars) == 0 {
		return
	}
	names := make([]string, len(b.Groups))
	for i, g := range b.Groups {
		names[i] = g.Label
	}
	side := nameColumn(names)
	n, buckets := len(b.Groups), len(b.Groups[0].Bars)
	span := 1 - 2*side - 0.02
	x := func(i int) float64 { return side + 0.01 + middle(i, buckets)*span }
	y := func(r int) float64 { return (float64(r) - 0.5) / float64(n) }
	c.Height = rowsHeight(n, 7)
	for _, g := range b.Groups {
		pts := make([][2]float64, buckets)
		for i, r := range g.Ranks {
			pts[i] = [2]float64{x(i), y(r)}
		}
		if len(pts) > 1 {
			c.Marks = append(c.Marks, document.Mark{Kind: document.LineMark, Points: pts, Tone: tone(g.Slot), Stroke: 1.8})
		}
	}
	for _, g := range b.Groups {
		for i, r := range g.Ranks {
			c.Marks = append(c.Marks, document.Mark{Kind: document.DotMark, X: x(i), Y: y(r), W: 0.009,
				Tone: tone(g.Slot), Label: g.Label + " · " + g.Bars[i].Label, Value: g.Bars[i].Formatted},
				rankMark(x(i), y(r), r, tone(g.Slot)))
		}
		first, last := g.Ranks[0], g.Ranks[buckets-1]
		c.Marks = append(c.Marks, text(side, y(first), cut(g.Label, nameRunes), "ink", document.EndAnchor, false),
			text(1-side, y(last), cut(g.Label, nameRunes), "ink", document.StartAnchor, false))
	}
	c.XTicks = shiftedTo(categories(labelsOf(b.Groups[0].Bars)), side+0.01, span)
}

// shiftedTo places ticks laid across a whole box along a span of it from
// left.
func shiftedTo(ticks []document.Tick, left, span float64) []document.Tick {
	for i := range ticks {
		ticks[i].At = left + ticks[i].At*span
	}
	return ticks
}

// rankMark is a place written small inside its dot.
func rankMark(x, y float64, r int, colour string) document.Mark {
	m := text(x, y, fmt.Sprint(r), inkOn(colour), "", true)
	m.Size = 6
	return m
}
