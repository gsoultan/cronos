// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for candle.go.

package definition

import (
	"errors"
	"strings"
	"testing"
)

func TestACandlestickIsChecked(t *testing.T) {
	ohlc := []Metric{{Field: "open", Aggregate: "avg"}, {Field: "high", Aggregate: "max"},
		{Field: "low", Aggregate: "min"}, {Field: "close", Aggregate: "avg"}}
	candle := func(edit func(*Block)) Block {
		b := Block{Kind: ChartBlock, Chart: CandlestickChart, X: DimensionRef{Field: "month", Grain: "month"},
			Metrics: append([]Metric(nil), ohlc...)}
		edit(&b)
		return b
	}
	if err := candle(func(*Block) {}).validateChart("interactive", 0); err != nil {
		t.Fatalf("a plain candlestick was refused: %v", err)
	}
	for _, c := range []struct {
		name string
		b    Block
		says string
	}{
		{"three metrics", candle(func(b *Block) { b.Metrics = b.Metrics[:3] }), "want four"},
		{"no metrics", candle(func(b *Block) { b.Metrics = nil; b.Y = MeasureRef{Field: "close"} }), "sets y"},
		{"no x", candle(func(b *Block) { b.X = DimensionRef{} }), "needs x"},
		{"a series", candle(func(b *Block) { b.Series = DimensionRef{Field: "ticker"} }), "cannot draw"},
	} {
		err := c.b.validateChart("interactive", 0)
		if !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: %v, want it to say %q", c.name, err, c.says)
		}
	}
}
