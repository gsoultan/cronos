// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// printControl draws a control chart's band and its points beyond it for paper.

package run

import (
	"slices"

	"github.com/gsoultan/cronos/internal/core/document"
)

// printControl shades a control chart's band under its line, and rings each
// point beyond a limit in red over it, as the screen does: the band is where
// the process is expected to stay, and the red points are the ones worth a
// question. The limits themselves are reference lines, named by referencesOn.
func printControl(c *document.Chart, b Block) {
	l := b.Limits
	if l == nil || b.YAxis == nil || len(b.Series) == 0 {
		return
	}
	lo, hi := b.YAxis.Min, b.YAxis.Max
	floor := lo
	if l.Lower != nil {
		floor = *l.Lower
	}
	top, bottom := 1-norm(l.Upper, lo, hi), 1-norm(floor, lo, hi)
	band := document.Mark{Kind: document.RectMark, X: 0, Y: top, W: 1, H: bottom - top, Tone: "neutral-wash"}
	c.Marks = slices.Insert(c.Marks, 0, band)
	for _, i := range b.Outside {
		if i >= len(b.Series) {
			continue
		}
		y := 1 - norm(b.Series[i].Value, lo, hi)
		c.Marks = append(c.Marks, document.Mark{Kind: document.DotMark,
			X: middle(i, len(b.Series)), Y: y, W: pointRadius * 1.5, Tone: "down"})
	}
}
