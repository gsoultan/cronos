// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// printForecast draws a line's trend and forecast for paper.

package run

import "github.com/gsoultan/cronos/internal/core/document"

// printForecast draws, under the line, the range the periods ahead are likely
// to fall in, from the last point drawn outward; the trend dashed along the
// data and on through the periods ahead; and a dot at each period's forecast
// with its figure above it. The line itself is drawn over all of it, so what
// was measured is never behind what was guessed.
func printForecast(c *document.Chart, b Block, lo, hi float64) {
	f := b.Forecast
	n := len(f.Fit)
	if n == 0 || len(b.Series) != n || len(f.Ahead) == 0 {
		return
	}
	total := n + len(f.Ahead)
	y := func(v float64) float64 { return 1 - norm(v, lo, hi) }
	last := [2]float64{middle(n-1, total), y(b.Series[n-1].Value)}

	band := [][2]float64{last}
	for k, a := range f.Ahead {
		band = append(band, [2]float64{middle(n+k, total), y(a.High)})
	}
	for k := len(f.Ahead) - 1; k >= 0; k-- {
		band = append(band, [2]float64{middle(n+k, total), y(f.Ahead[k].Low)})
	}
	c.Marks = append(c.Marks, document.Mark{Kind: document.PolyMark, Points: band, Tone: "series-1-wash"})

	trend := make([][2]float64, 0, total)
	for i, p := range f.Fit {
		trend = append(trend, [2]float64{middle(i, total), y(p.Value)})
	}
	for k, a := range f.Ahead {
		trend = append(trend, [2]float64{middle(n+k, total), y(a.Value)})
	}
	c.Marks = append(c.Marks, document.Mark{Kind: document.LineMark, Points: trend,
		Tone: "series-1", Stroke: 1, Dash: true})
	for k, a := range f.Ahead {
		x, at := middle(n+k, total), y(a.Value)
		c.Marks = append(c.Marks,
			document.Mark{Kind: document.DotMark, X: x, Y: at, W: pointRadius, Tone: "series-1-soft"})
		if len(f.Ahead) <= 6 {
			c.Marks = append(c.Marks, text(x, y(a.High)-0.04, a.Formatted, "muted", "", false))
		}
	}
}

// aheadLabels names the periods a line's forecast runs through, for its axis.
func aheadLabels(b Block) []string {
	if b.Forecast == nil {
		return nil
	}
	out := make([]string, len(b.Forecast.Ahead))
	for i, a := range b.Forecast.Ahead {
		out[i] = a.Label
	}
	return out
}
