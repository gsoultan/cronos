// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// printBeeswarm draws a beeswarm's dots for paper.

package run

import (
	"math"

	"github.com/gsoultan/cronos/internal/core/document"
)

// beeswarmHeight is how tall a printed beeswarm is, in millimetres: set
// rather than left to the template, because how far apart two dots sit
// sideways is measured against how far apart they sit up the page.
const beeswarmHeight = 60.0

// printBeeswarm draws a beeswarm as the screen does: each category's dots up
// the scale on the left, pushed out either side of its column's middle where
// they would overlap, and its median a short rule across them.
func printBeeswarm(c *document.Chart, b Block) {
	if len(b.Spreads) == 0 || b.YAxis == nil {
		return
	}
	c.Height = beeswarmHeight
	y := func(v float64) float64 { return 1 - norm(v, b.YAxis.Min, b.YAxis.Max) }
	n := len(b.Spreads)
	r := 0.8 // millimetres
	half := minOf(0.42/float64(n), 0.2) * columnWidth
	var labels []string
	for i, s := range b.Spreads {
		mid := middle(i, n)
		ys := make([]float64, len(s.Dots))
		for k, d := range s.Dots {
			ys[k] = y(d.At) * beeswarmHeight
		}
		// Smaller dots where a crowd has no room for these.
		dot := r
		xs, ok := swarm(ys, dot, half)
		for t := 0; t < 4 && !ok; t++ {
			dot *= 0.8
			xs, ok = swarm(ys, dot, half)
		}
		for k, dx := range xs {
			c.Marks = append(c.Marks, document.Mark{Kind: document.DotMark, X: mid + dx/columnWidth,
				Y: ys[k] / beeswarmHeight, W: dot / columnWidth, Tone: "series-1"})
		}
		w := minOf(half, 12) / columnWidth
		c.Marks = append(c.Marks, stroke(1.2, "ink", [2]float64{mid - w, y(s.Median)}, [2]float64{mid + w, y(s.Median)}))
		labels = append(labels, s.Label)
	}
	c.Ticks = ticksOf(b.YAxis)
	if n > 1 || labels[0] != "" {
		c.XTicks = categories(labels)
	}
}

// swarm places dots of radius r at heights ys, each as near the middle as it
// can sit without touching one already placed, trying either side in turn,
// and never further out than half: a dot that finds no room there stays on
// the middle line over the others. Returns each dot's offset from the middle,
// and whether every dot found room.
func swarm(ys []float64, r, half float64) ([]float64, bool) {
	out := make([]float64, len(ys))
	placed := make([]int, 0, len(ys))
	gap := 2 * r * 1.05
	ok := true
	for k, y := range ys {
		for step := 0; ; step++ {
			dx := float64((step+1)/2) * r * 0.9
			if step%2 == 1 {
				dx = -dx
			}
			if math.Abs(dx) > half {
				out[k], ok = 0, false
				break
			}
			if clear(ys, out, placed, y, dx, gap) {
				out[k] = dx
				break
			}
		}
		placed = append(placed, k)
	}
	return out, ok
}

// clear reports whether a dot at (dx, y) keeps gap from every placed dot.
func clear(ys, xs []float64, placed []int, y, dx, gap float64) bool {
	for _, j := range placed {
		if math.Hypot(xs[j]-dx, ys[j]-y) < gap {
			return false
		}
	}
	return true
}
