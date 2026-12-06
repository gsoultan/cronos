// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// printWaffle draws a waffle's hundred squares for paper.

package run

import "github.com/gsoultan/cronos/internal/core/document"

// printWaffle draws a waffle as the screen does: ten rows of ten squares in a
// square box, filled row by row from the top left, the largest category
// first, each category its own colour; and a key naming each with its share.
// Squares no category filled — where nothing was above nothing — are drawn as
// outlines, so the grid still reads as a hundred.
func printWaffle(c *document.Chart, b Block) {
	if len(b.Squares) == 0 {
		return
	}
	c.Square = true
	const side, gap = 0.1, 0.012
	k := 0
	place := func(t string) {
		x, y := float64(k%10)*side, float64(k/10)*side
		c.Marks = append(c.Marks, document.Mark{Kind: document.RectMark,
			X: x + gap/2, Y: y + gap/2, W: side - gap, H: side - gap, Tone: t})
		k++
	}
	for _, s := range b.Squares {
		for range s.Count {
			if k < WaffleSquares {
				place(tone(s.Slot))
			}
		}
		if s.Count > 0 {
			c.Keys = append(c.Keys, document.Key{Tone: tone(s.Slot), Label: s.Label + " " + s.Said})
		}
	}
	for k < WaffleSquares {
		place("line")
	}
}
