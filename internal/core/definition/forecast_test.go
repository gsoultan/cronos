// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for forecast.go, steps, and the marimekko's, waffle's and tree's series.

package definition

import (
	"errors"
	"strings"
	"testing"
)

func TestAForecastIsChecked(t *testing.T) {
	line := func(edit func(*Block)) Block {
		b := Block{Kind: ChartBlock, Chart: LineChart, X: DimensionRef{Field: "ordered_at", Grain: "month"},
			Y: MeasureRef{Field: "revenue"}, Forecast: 3}
		edit(&b)
		return b
	}
	for _, ok := range []Block{line(func(*Block) {}), line(func(b *Block) { b.X.Grain = "quarter" })} {
		if err := ok.validateChart("interactive", 0); err != nil {
			t.Fatalf("a plain forecast was refused: %v", err)
		}
	}
	for _, c := range []struct {
		name string
		b    Block
		says string
	}{
		{"on a column", line(func(b *Block) { b.Chart = ColumnChart }), "only a line"},
		{"split", line(func(b *Block) { b.Series = DimensionRef{Field: "region"} }), "split by series"},
		{"by day", line(func(b *Block) { b.X.Grain = "day" }), "month, quarter or year"},
		{"not a date", line(func(b *Block) { b.X = DimensionRef{Field: "region"} }), "month, quarter or year"},
		{"too far", line(func(b *Block) { b.Forecast = 25 }), "want 1 to 24"},
		{"backwards", line(func(b *Block) { b.Forecast = -1 }), "want 1 to 24"},
	} {
		err := c.b.validateChart("interactive", 0)
		if !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: %v, want it to say %q", c.name, err, c.says)
		}
	}
}

func TestAMarimekkoNeedsItsSeries(t *testing.T) {
	b := Block{Kind: ChartBlock, Chart: MarimekkoChart, X: DimensionRef{Field: "region"},
		Series: DimensionRef{Field: "channel"}, Y: MeasureRef{Field: "revenue"}}
	if err := b.validateChart("interactive", 0); err != nil {
		t.Fatalf("a plain marimekko was refused: %v", err)
	}
	b.Series = DimensionRef{}
	if err := b.validateChart("interactive", 0); !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), "needs series") {
		t.Errorf("a marimekko with nothing to split its columns by: %v", err)
	}
}

func TestAWaffleTakesNoSeries(t *testing.T) {
	b := Block{Kind: ChartBlock, Chart: WaffleChart, X: DimensionRef{Field: "channel"}, Y: MeasureRef{Field: "revenue"}}
	if err := b.validateChart("interactive", 0); err != nil {
		t.Fatalf("a plain waffle was refused: %v", err)
	}
	b.Series = DimensionRef{Field: "region"}
	if err := b.validateChart("interactive", 0); !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), "cannot draw") {
		t.Errorf("a waffle split by series: %v", err)
	}
}

func TestATreeNeedsItsParents(t *testing.T) {
	b := Block{Kind: ChartBlock, Chart: TreeChart, X: DimensionRef{Field: "team"},
		Series: DimensionRef{Field: "reports_to"}, Y: MeasureRef{Field: "headcount"}}
	if err := b.validateChart("interactive", 0); err != nil {
		t.Fatalf("a plain tree was refused: %v", err)
	}
	b.Series = DimensionRef{}
	if err := b.validateChart("interactive", 0); !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), "needs series") {
		t.Errorf("a tree with no parents: %v", err)
	}
}

func TestStepsAreALineOrAnAreasAlone(t *testing.T) {
	b := Block{Kind: ChartBlock, Chart: AreaChart, X: DimensionRef{Field: "day", Grain: "month"},
		Y: MeasureRef{Field: "price"}, Step: true}
	if err := b.validateChart("interactive", 0); err != nil {
		t.Fatalf("a stepped area was refused: %v", err)
	}
	b.Chart = ColumnChart
	if err := b.validateChart("interactive", 0); !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), "only a line or an area") {
		t.Errorf("a stepped column: %v", err)
	}
}

func TestASmoothedLineIsNeitherStepsNorAColumn(t *testing.T) {
	b := Block{Kind: ChartBlock, Chart: LineChart, X: DimensionRef{Field: "day", Grain: "month"},
		Y: MeasureRef{Field: "price"}, Smooth: true}
	if err := b.validateChart("interactive", 0); err != nil {
		t.Fatalf("a smoothed line was refused: %v", err)
	}
	b.Step = true
	if err := b.validateChart("interactive", 0); !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), "choose one") {
		t.Errorf("a smoothed, stepped line: %v", err)
	}
	b.Step, b.Chart = false, ColumnChart
	if err := b.validateChart("interactive", 0); !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), "only a line or an area") {
		t.Errorf("a smoothed column: %v", err)
	}
}
