// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for levels.go, and for the bump chart's required series.

package definition

import (
	"errors"
	"strings"
	"testing"
)

func TestADivergingChartIsChecked(t *testing.T) {
	split := func(edit func(*Block)) Block {
		b := Block{Kind: ChartBlock, Chart: DivergingChart, X: DimensionRef{Field: "question"},
			Series: DimensionRef{Field: "answer"}, Y: MeasureRef{Field: "id", Aggregate: "count"},
			Levels: []string{"Disagree", "Neutral", "Agree"}}
		edit(&b)
		return b
	}
	for _, ok := range []Block{split(func(*Block) {}), split(func(b *Block) { b.Levels = nil })} {
		if err := ok.validateChart("interactive", 0); err != nil {
			t.Fatalf("a plain diverging chart was refused: %v", err)
		}
	}
	for _, c := range []struct {
		name string
		b    Block
		says string
	}{
		{"no series", split(func(b *Block) { b.Series = DimensionRef{} }), "needs series"},
		{"one level", split(func(b *Block) { b.Levels = []string{"Agree"} }), "want 2 to 7"},
		{"a level twice", split(func(b *Block) { b.Levels = []string{"Agree", "Agree"} }), "twice"},
		{"a blank level", split(func(b *Block) { b.Levels = []string{"Agree", ""} }), "blank"},
		{"stacked", split(func(b *Block) { b.Stacked = StackedParts }), "cannot be"},
		{"levels on a bar", Block{Kind: ChartBlock, Chart: BarChart, Levels: []string{"a", "b"},
			X: DimensionRef{Field: "q"}, Y: MeasureRef{Field: "id"}}, "has none"},
	} {
		err := c.b.validateChart("interactive", 0)
		if !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: %v, want it to say %q", c.name, err, c.says)
		}
	}
}

func TestABumpChartNeedsItsSeries(t *testing.T) {
	b := Block{Kind: ChartBlock, Chart: BumpChart, X: DimensionRef{Field: "month", Grain: "month"},
		Series: DimensionRef{Field: "rep"}, Y: MeasureRef{Field: "amount"}}
	if err := b.validateChart("interactive", 0); err != nil {
		t.Fatalf("a plain bump chart was refused: %v", err)
	}
	b.Series = DimensionRef{}
	if err := b.validateChart("interactive", 0); !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), "needs series") {
		t.Errorf("a bump chart of nothing to rank: %v", err)
	}
}
