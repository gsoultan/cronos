// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// printMekko draws a marimekko's columns for paper.

package run

import "github.com/gsoultan/cronos/internal/core/document"

// printMekko draws a marimekko as the screen does: each column as wide as its
// share of the whole, its parts stacked down it by their shares, each part's
// share written in it where it has the room, each column named under it with
// its own share, and a key of the series.
func printMekko(c *document.Chart, b Block) {
	if len(b.Segments) == 0 {
		return
	}
	const gap = 0.002
	for _, s := range b.Segments {
		w := s.To - s.From - gap
		if w <= 0 {
			continue
		}
		for _, p := range s.Parts {
			h := p.To - p.From
			if h <= 0 {
				continue
			}
			t := tone(p.Slot)
			c.Marks = append(c.Marks, document.Mark{Kind: document.RectMark, X: s.From, Y: p.From,
				W: w, H: h - gap, Tone: t, Label: s.Label + " · " + p.Label, Value: p.Formatted})
			if fits(p.Said, w) && h >= wordHeight {
				c.Marks = append(c.Marks, text(s.From+w/2, p.From+h/2, p.Said, inkOn(t), "", false))
			}
		}
		// Named with its share where both fit, by name alone where only that
		// does, and not at all where a sliver would run into its neighbour.
		switch named := s.Label + " " + s.Said; {
		case fits(named, w):
			c.XTicks = append(c.XTicks, document.Tick{At: s.From + w/2, Label: named})
		case fits(s.Label, w):
			c.XTicks = append(c.XTicks, document.Tick{At: s.From + w/2, Label: s.Label})
		}
	}
	for _, p := range b.Segments[0].Parts {
		c.Keys = append(c.Keys, document.Key{Tone: tone(p.Slot), Label: p.Label})
	}
}
