// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// A candlestick chart's candles: each period's open, high, low and close.

package run

import "github.com/gsoultan/cronos/internal/core/definition"

// Candle is one period of a candlestick chart: where it opened, its high,
// its low and where it closed, each as a figure, and whether it closed at or
// above where it opened.
type Candle struct {
	Label string  `json:"label"`
	Open  float64 `json:"open"`
	High  float64 `json:"high"`
	Low   float64 `json:"low"`
	Close float64 `json:"close"`
	// Said is the four figures in the same order, formatted.
	Said [4]string `json:"said"`
	Up   bool      `json:"up"`
}

// readCandles reads a candlestick chart's four metrics a bucket, in the
// order a price is quoted, and the scale they are read against: over where
// they are, from the lowest low to the highest high, not from nothing — a
// price moving between 92 and 108 is a line along the top of a scale from 0.
//
// A high below the body or a low above it — the metrics named in the wrong
// order, or a source that rounds them apart — is widened to the body, so a
// wick never points inward.
func readCandles(blk definition.Block, rows Rows) ([]Candle, Axis, error) {
	tracks, _, _, err := readCombo(blk, rows)
	if err != nil || len(tracks) < 4 {
		return []Candle{}, Axis{}, err
	}
	out := make([]Candle, len(tracks[0].Bars))
	var reach []float64
	for i := range out {
		c := Candle{Label: tracks[0].Bars[i].Label, Open: tracks[0].Bars[i].Value,
			High: tracks[1].Bars[i].Value, Low: tracks[2].Bars[i].Value, Close: tracks[3].Bars[i].Value}
		c.High = max(c.High, c.Open, c.Close)
		c.Low = min(c.Low, c.Open, c.Close)
		c.Up = c.Close >= c.Open
		c.Said = [4]string{compact(c.Open), compact(c.High), compact(c.Low), compact(c.Close)}
		reach = append(reach, c.High, c.Low)
		out[i] = c
	}
	return out, spanAxis(reach), nil
}

// writeCandles writes a candlestick's figures and scale in its first
// metric's format: the four are one price, quoted four ways.
func (b *Block) writeCandles(nf numberFormat) {
	if nf.plain() {
		return
	}
	for i := range b.Candles {
		c := &b.Candles[i]
		c.Said = [4]string{nf.short(c.Open), nf.short(c.High), nf.short(c.Low), nf.short(c.Close)}
	}
	writeAxis(b.YAxis, nf)
}
