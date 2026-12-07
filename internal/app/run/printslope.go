// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// printSlope draws a slope chart's lines, ends and labels for paper.

package run

import (
	"math"
	"slices"
	"unicode/utf8"

	"github.com/gsoultan/cronos/internal/core/document"
)

// printSlope draws a slope chart as the screen does: a rule at the first
// period and one at the last, named above them, a line a series between its
// two values — blue where it rose, red where it fell — and its figure and
// name at each end, pushed apart where two values are close.
func printSlope(c *document.Chart, b Block) {
	var groups []Group
	for _, g := range b.Groups {
		if len(g.Bars) == 2 {
			groups = append(groups, g)
		}
	}
	if len(groups) == 0 {
		return
	}
	lo, hi := math.Inf(1), math.Inf(-1)
	names := make([]string, len(groups))
	for i, g := range groups {
		names[i] = g.Label
		for _, v := range g.Bars {
			lo, hi = math.Min(lo, v.Value), math.Max(hi, v.Value)
		}
	}
	if hi <= lo {
		hi = lo + 1
	}
	// The figures in a column as wide as the longest needs, the names
	// beside them: a name a value-room away from its figure reads as a
	// different row's.
	figures := 0
	for _, g := range groups {
		for _, v := range g.Bars {
			figures = max(figures, utf8.RuneCountInString(v.Formatted))
		}
	}
	figure := float64(figures)*runeWidth*1.15/columnWidth + 0.012
	side := nameColumn(names)
	left, right := side+figure+0.01, 1-side-figure-0.01
	c.Height = rowsHeight(len(groups), 7)
	// A line of 6pt type and a little air, as a share of the box's height.
	lane := 3.2 / c.Height
	y := func(v float64) float64 { return 0.08 + 0.9*(1-(v-lo)/(hi-lo)) }
	for k, x := range []float64{left, right} {
		c.Marks = append(c.Marks, document.Mark{Kind: document.LineMark, Tone: "neutral", Stroke: 0.4,
			Points: [][2]float64{{x, 0.05}, {x, 1}}})
		c.XTicks = append(c.XTicks, document.Tick{At: x, Label: groups[0].Bars[k].Label})
	}
	at := [2][]float64{}
	for k := range at {
		want := make([]float64, len(groups))
		for i, g := range groups {
			want[i] = y(g.Bars[k].Value)
		}
		at[k] = apart(want, lane, 1)
	}
	for i, g := range groups {
		a, z := g.Bars[0], g.Bars[1]
		colour := "neutral"
		if z.Value > a.Value {
			colour = "up"
		} else if z.Value < a.Value {
			colour = "down"
		}
		c.Marks = append(c.Marks,
			document.Mark{Kind: document.LineMark, Tone: colour, Stroke: 1.4,
				Points: [][2]float64{{left, y(a.Value)}, {right, y(z.Value)}}},
			document.Mark{Kind: document.DotMark, X: left, Y: y(a.Value), W: 0.0045, Tone: colour, Label: g.Label + " · " + a.Label, Value: a.Formatted},
			document.Mark{Kind: document.DotMark, X: right, Y: y(z.Value), W: 0.0045, Tone: colour, Label: g.Label + " · " + z.Label, Value: z.Formatted},
			text(left-0.012, at[0][i], a.Formatted, "ink", document.EndAnchor, true),
			text(left-figure-0.006, at[0][i], cut(g.Label, nameRunes), "ink", document.EndAnchor, false),
			text(right+0.012, at[1][i], z.Formatted, "ink", document.StartAnchor, true),
			text(right+figure+0.006, at[1][i], cut(g.Label, nameRunes), "ink", document.StartAnchor, false))
	}
}

// apart keeps places wanted along one side in their order and at least a lane
// from each other: pushed down past their neighbours, then back up from the
// bottom.
func apart(want []float64, lane, bottom float64) []float64 {
	order := make([]int, len(want))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(p, q int) int { return cmpFloat(want[p], want[q]) })
	out := slices.Clone(want)
	prev := math.Inf(-1)
	for _, i := range order {
		out[i] = math.Max(out[i], prev+lane)
		prev = out[i]
	}
	next := bottom + lane
	for k := len(order) - 1; k >= 0; k-- {
		i := order[k]
		out[i] = math.Min(out[i], next-lane)
		next = out[i]
	}
	return out
}

func cmpFloat(a, b float64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}
