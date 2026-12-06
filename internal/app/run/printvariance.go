// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// printVariance draws a variance chart's rows for paper.

package run

import (
	"math"

	"github.com/gsoultan/cronos/internal/core/document"
)

// printVariance draws a variance chart as the screen does: a row per
// category, its name on the left, a bar from nothing to its gap — blue where
// the gap is good news and red where it is not — and the gap with its share
// of the plan past the bar's end, all read along one scale under the box.
func printVariance(c *document.Chart, b Block) {
	if len(b.Variances) == 0 || b.XAxis == nil {
		return
	}
	labels := make([]string, len(b.Variances))
	words := make([]string, len(b.Variances))
	longest := 0
	for i, v := range b.Variances {
		labels[i], words[i] = v.Label, varianceWords(v)
		longest = max(longest, len([]rune(words[i])))
	}
	names := nameColumn(labels) + 0.02
	// Room for the words on each side a gap runs to: a shortfall's sit left
	// of its bar.
	room := math.Min(0.24, float64(longest)*runeWidth/columnWidth+0.02)
	left, right := 0.0, 0.0
	for _, v := range b.Variances {
		if v.Gap < 0 {
			left = room
		} else if v.Gap > 0 {
			right = room
		}
	}
	span := 1 - names - left - right
	x := func(v float64) float64 { return names + left + norm(v, b.XAxis.Min, b.XAxis.Max)*span }
	slot := 1.0 / float64(len(b.Variances))
	c.Height = rowsHeight(len(b.Variances), 7)
	for _, t := range b.XAxis.Ticks {
		at := names + left + t.At*span
		c.Marks = append(c.Marks, document.Mark{Kind: document.LineMark, Tone: "line", Stroke: 0.4,
			Points: [][2]float64{{at, 0}, {at, 1}}})
		c.XTicks = append(c.XTicks, document.Tick{At: at, Label: t.Label})
	}
	c.Marks = append(c.Marks, document.Mark{Kind: document.LineMark, Tone: "neutral", Stroke: 0.8,
		Points: [][2]float64{{x(0), 0}, {x(0), 1}}})
	for i, v := range b.Variances {
		top, h := float64(i)*slot+slot*0.2, slot*0.6
		bar := barMark(x, v.Gap, top, h, varianceTone(v))
		bar.Label, bar.Value = v.Label, v.ActualSaid
		c.Marks = append(c.Marks, bar, name(v.Label, top+h/2), valueAt(x, v.Gap, words[i], top+h/2))
	}
	if len(b.Ends) == 2 {
		c.Keys = []document.Key{{Tone: "up", Label: "Better than " + b.Ends[0]},
			{Tone: "down", Label: "Worse than " + b.Ends[0]}}
	}
}

// varianceWords is what a row says past its bar: the gap, and its share of
// the plan where the plan was something.
func varianceWords(v Variance) string {
	if v.Share == "" {
		return v.GapSaid
	}
	return v.GapSaid + " (" + v.Share + ")"
}

func varianceTone(v Variance) string {
	if v.Good {
		return "up"
	}
	return "down"
}
