// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// printRadial draws a radial bar chart's rings for paper.

package run

import (
	"math"
	"unicode/utf8"

	"github.com/gsoultan/cronos/internal/core/document"
)

const (
	// radialRings is as many rings as the screen draws, the largest first.
	radialRings = 8
	// radialSide is how wide the chart is printed, in millimetres: square, so
	// its rings are round, and as wide as a radar's.
	radialSide = 70.0
	// radialRune is a character of its labels as a share of that width.
	radialRune = runeWidth * 1.05 / radialSide
)

// printRadial draws a radial bar chart as the screen does: a ring a category,
// the largest outermost, its arc from twelve o'clock as far as its share of
// the largest's three quarters of a turn over a pale track, and its name and
// figure left of twelve, in the quarter the arcs leave clear.
func printRadial(c *document.Chart, series []Bar) {
	rows := series[:min(len(series), radialRings)]
	most := 0.0
	for _, s := range rows {
		most = math.Max(most, s.Value)
	}
	if len(rows) == 0 || most <= 0 {
		return
	}
	lane := 0.72 / float64(len(rows))
	thick := math.Min(lane*0.7, 0.1)
	for i, s := range rows {
		outer := 1 - float64(i)*lane
		inner := outer - thick
		span := 0.75 * math.Max(s.Value, 0) / most
		mid := 0.5 - (outer+inner)/4
		c.Marks = append(c.Marks,
			document.Mark{Kind: document.PolyMark, Points: ringSlice(-0.25, 0.75, inner, outer), Tone: "neutral-wash"},
			document.Mark{Kind: document.PolyMark, Points: ringSlice(-0.25, math.Max(span, 0.002), inner, outer),
				Tone: tone(i), Label: s.Label, Value: s.Formatted},
			text(0.49, mid, s.Formatted, "ink", document.EndAnchor, true))
		// Left of the figure, as long as the quarter leaves it room.
		figure := radialRune * float64(utf8.RuneCountInString(s.Formatted))
		room := int((0.47 - figure) / radialRune)
		c.Marks = append(c.Marks, text(0.47-figure, mid, cut(s.Label, max(room, 3)), "ink", document.EndAnchor, false))
	}
}
