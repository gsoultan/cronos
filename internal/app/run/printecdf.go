// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// printEcdf draws a cumulative share's stepped lines for paper.

package run

import "github.com/gsoultan/cronos/internal/core/document"

// printEcdf draws a cumulative share as the screen does: each category's line
// along the number's scale, flat where no row falls and rising through each
// ranked group to the share of rows at or below it, from none on the left to
// all on the right, the share up the left in quarters — and a key where there
// is more than one category.
func printEcdf(c *document.Chart, b Block) {
	if len(b.Spreads) == 0 || b.XAxis == nil || b.YAxis == nil {
		return
	}
	for i, s := range b.Spreads {
		if line := risePoints(s.Rises, b.XAxis); len(line) > 1 {
			c.Marks = append(c.Marks, stroke(1.2, tone(i), line...))
		}
	}
	c.Marks = append(c.Marks, stroke(0.6, "neutral", [2]float64{0, 1}, [2]float64{1, 1}))
	c.Ticks = ticksOf(b.YAxis)
	c.XTicks = ticksOf(b.XAxis)
	if len(b.Spreads) > 1 {
		for i, s := range b.Spreads {
			c.Keys = append(c.Keys, document.Key{Tone: tone(i), Label: s.Label})
		}
	}
}

// risePoints places a cumulative share's line across the box, the share
// measured down from the top: along the floor from the left edge, across and
// up each group's rise, then along the top to the right edge.
func risePoints(rises []Rise, a *Axis) [][2]float64 {
	if len(rises) == 0 {
		return nil
	}
	x := func(v float64) float64 { return norm(v, a.Min, a.Max) }
	out := [][2]float64{{0, 1}}
	below := 0.0
	for _, r := range rises {
		out = append(out, [2]float64{x(r.From), 1 - below}, [2]float64{x(r.To), 1 - r.Share})
		below = r.Share
	}
	return append(out, [2]float64{1, 1 - below})
}
