// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// printDiverging draws a diverging chart's rows for paper.

package run

import "github.com/gsoultan/cronos/internal/core/document"

// printDiverging draws a diverging chart as the screen does: a row per
// category, its name on the left, its parts end to end either side of a
// middle line, each part's share written in it where it has the room, and a
// key of the levels in order.
func printDiverging(c *document.Chart, b Block) {
	if len(b.Divergences) == 0 || b.XAxis == nil {
		return
	}
	labels := make([]string, len(b.Divergences))
	for i, d := range b.Divergences {
		labels[i] = d.Label
	}
	names := nameColumn(labels) + 0.02
	span := 1 - names - 0.01
	x := func(v float64) float64 { return names + norm(v, b.XAxis.Min, b.XAxis.Max)*span }
	slot := 1.0 / float64(len(b.Divergences))
	c.Height = rowsHeight(len(b.Divergences), 7)
	for _, t := range b.XAxis.Ticks {
		at := names + t.At*span
		c.Marks = append(c.Marks, document.Mark{Kind: document.LineMark, Tone: "line", Stroke: 0.4,
			Points: [][2]float64{{at, 0}, {at, 1}}})
		c.XTicks = append(c.XTicks, document.Tick{At: at, Label: t.Label})
	}
	for i, d := range b.Divergences {
		top, h := float64(i)*slot+slot*0.18, slot*0.64
		c.Marks = append(c.Marks, name(d.Label, top+h/2))
		for j, p := range d.Parts {
			if p.Share <= 0 || j >= len(b.Levels) {
				continue
			}
			tone := b.Levels[j].Tone
			c.Marks = append(c.Marks, document.Mark{Kind: document.RectMark, X: x(p.From), Y: top,
				W: x(p.To) - x(p.From), H: h, Tone: tone, Label: d.Label + " · " + b.Levels[j].Label, Value: p.Said})
			if fits(p.Said, x(p.To)-x(p.From)) {
				c.Marks = append(c.Marks, text((x(p.From)+x(p.To))/2, top+h/2, p.Said, inkOn(tone), "", false))
			}
		}
	}
	c.Marks = append(c.Marks, document.Mark{Kind: document.LineMark, Tone: "ink", Stroke: 0.6,
		Points: [][2]float64{{x(0), 0}, {x(0), 1}}})
	for _, l := range b.Levels {
		c.Keys = append(c.Keys, document.Key{Tone: l.Tone, Label: l.Label})
	}
}
