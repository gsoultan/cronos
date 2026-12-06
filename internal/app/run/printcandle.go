// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// printCandles draws a candlestick chart's candles for paper.

package run

import "github.com/gsoultan/cronos/internal/core/document"

// printCandles draws a candlestick chart as the screen does: a wick from each
// period's low to its high, and over it a body from where it opened to where
// it closed, in the rising tone where it closed at or above its open and the
// falling one where it closed below. A body with no height — it closed where
// it opened — is drawn as a hairline, so the period still shows.
func printCandles(c *document.Chart, b Block) {
	if len(b.Candles) == 0 || b.YAxis == nil {
		return
	}
	lo, hi := b.YAxis.Min, b.YAxis.Max
	y := func(v float64) float64 { return 1 - norm(v, lo, hi) }
	n := len(b.Candles)
	body := minOf(0.6/float64(n), 0.05)
	labels := make([]string, n)
	for i, k := range b.Candles {
		x := middle(i, n)
		t := "down"
		if k.Up {
			t = "up"
		}
		top, bottom := y(max(k.Open, k.Close)), y(min(k.Open, k.Close))
		c.Marks = append(c.Marks,
			document.Mark{Kind: document.LineMark, Tone: t, Stroke: 0.8,
				Points: [][2]float64{{x, y(k.High)}, {x, y(k.Low)}}},
			document.Mark{Kind: document.RectMark, X: x - body/2, Y: top, W: body,
				H: maxOf(bottom-top, 0.004), Tone: t, Label: k.Label,
				Value: k.Said[0] + " → " + k.Said[3]})
		labels[i] = k.Label
	}
	c.Ticks, c.XTicks = ticksOf(b.YAxis), categories(labels)
	c.Keys = []document.Key{{Tone: "up", Label: "Closed higher"}, {Tone: "down", Label: "Closed lower"}}
}
