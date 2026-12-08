// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// printDotplot draws a dot plot's stacks for paper.

package run

import (
	"fmt"

	"github.com/gsoultan/cronos/internal/core/document"
)

// dotplotHeight is how tall a printed dot plot is, in millimetres.
const dotplotHeight = 50.0

// printDotplot draws a dot plot as the screen does: each bin a stack of dots
// from the floor, as wide as the bin, the number's scale along the bottom —
// and a key saying what a dot is where it is more than a row.
func printDotplot(c *document.Chart, b Block) {
	if len(b.Bins) == 0 || b.XAxis == nil {
		return
	}
	c.Height = dotplotHeight
	tallest := 1
	for _, bin := range b.Bins {
		tallest = max(tallest, stackOf(bin.Value, b.PerDot))
	}
	// A dot's diameter in millimetres: as wide as a bin, and no taller
	// than the fullest stack leaves room for.
	wide := columnWidth * (b.Bins[0].To - b.Bins[0].From) / (b.XAxis.Max - b.XAxis.Min)
	d := minOf(wide*0.9, dotplotHeight*0.95/float64(tallest))
	for _, bin := range b.Bins {
		mid := norm((bin.From+bin.To)/2, b.XAxis.Min, b.XAxis.Max)
		for k := range stackOf(bin.Value, b.PerDot) {
			c.Marks = append(c.Marks, document.Mark{Kind: document.DotMark, X: mid,
				Y: 1 - (float64(k)+0.5)*d/dotplotHeight, W: d * 0.36 / columnWidth, Tone: "series-1"})
		}
	}
	c.Marks = append(c.Marks, stroke(0.6, "neutral", [2]float64{0, 1}, [2]float64{1, 1}))
	c.XTicks = ticksOf(b.XAxis)
	if b.PerDot > 1 {
		c.Keys = []document.Key{{Tone: "series-1", Label: fmt.Sprintf("A dot is %d rows", b.PerDot)}}
	}
}
