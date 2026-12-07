// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// printButterfly draws a butterfly chart's two sides for paper.

package run

import (
	"math"

	"github.com/gsoultan/cronos/internal/core/document"
)

// printButterfly draws a butterfly as the screen does: each category named
// in a middle column, the first metric's bar running left from it and the
// second's right, both on one scale from nothing, each figure past its bar's
// end, and the two metrics named in the key.
func printButterfly(c *document.Chart, b Block) {
	if len(b.Dumbbells) == 0 {
		return
	}
	labels := make([]string, len(b.Dumbbells))
	most := 0.0
	for i, d := range b.Dumbbells {
		labels[i] = d.Label
		most = math.Max(most, math.Max(d.From, d.To))
	}
	if most <= 0 {
		most = 1
	}
	half := math.Min(nameColumn(labels), 0.24) / 2
	span := 0.5 - half - 0.01 - valueRoom
	slot := 1.0 / float64(len(b.Dumbbells))
	c.Height = rowsHeight(len(b.Dumbbells), 6)
	for i, d := range b.Dumbbells {
		named := text(0.5, 0, cut(d.Label, nameRunes), "ink", "", false)
		named.W = 2 * half
		y, h := float64(i)*slot+slot*0.18, slot*0.64
		mid := y + h/2
		named.Y = mid
		l, r := span*math.Max(d.From, 0)/most, span*math.Max(d.To, 0)/most
		c.Marks = append(c.Marks,
			document.Mark{Kind: document.RectMark, X: 0.5 - half - 0.01 - l, Y: y, W: math.Max(l, 0.003), H: h, Tone: tone(0),
				Label: d.Label, Value: d.FromSaid},
			document.Mark{Kind: document.RectMark, X: 0.5 + half + 0.01, Y: y, W: math.Max(r, 0.003), H: h, Tone: tone(1),
				Label: d.Label, Value: d.ToSaid},
			named,
			text(0.5-half-0.018-l, mid, d.FromSaid, "ink", document.EndAnchor, true),
			text(0.5+half+0.018+r, mid, d.ToSaid, "ink", document.StartAnchor, true))
	}
	if len(b.Ends) == 2 {
		c.Keys = []document.Key{{Tone: tone(0), Label: b.Ends[0]}, {Tone: tone(1), Label: b.Ends[1]}}
	}
}
