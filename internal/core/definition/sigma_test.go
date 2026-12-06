// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for sigma.go, and for the cohort chart's required periods.

package definition

import (
	"errors"
	"strings"
	"testing"
)

func TestAControlChartIsChecked(t *testing.T) {
	control := func(edit func(*Block)) Block {
		b := Block{Kind: ChartBlock, Chart: ControlChart, X: DimensionRef{Field: "opened", Grain: "week"},
			Y: MeasureRef{Field: "hours", Aggregate: "avg"}}
		edit(&b)
		return b
	}
	for _, ok := range []Block{control(func(*Block) {}), control(func(b *Block) { b.Sigma = 2 })} {
		if err := ok.validateChart("interactive", 0); err != nil {
			t.Fatalf("a plain control chart was refused: %v", err)
		}
	}
	if got := control(func(*Block) {}).Spread(); got != DefaultSigma {
		t.Errorf("no sigma draws its limits %g out, want %d", got, DefaultSigma)
	}
	for _, c := range []struct {
		name string
		b    Block
		says string
	}{
		{"a series", control(func(b *Block) { b.Series = DimensionRef{Field: "team"} }), "cannot draw"},
		{"too close", control(func(b *Block) { b.Sigma = 0.5 }), "between 1 and 6"},
		{"too far", control(func(b *Block) { b.Sigma = 7 }), "between 1 and 6"},
		{"no y", control(func(b *Block) { b.Y = MeasureRef{} }), "needs both x and y"},
		{"sigma on a line", Block{Kind: ChartBlock, Chart: LineChart, Sigma: 2,
			X: DimensionRef{Field: "q"}, Y: MeasureRef{Field: "id"}}, "has none"},
	} {
		err := c.b.validateChart("interactive", 0)
		if !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: %v, want it to say %q", c.name, err, c.says)
		}
	}
}

func TestACohortChartNeedsItsPeriods(t *testing.T) {
	b := Block{Kind: ChartBlock, Chart: CohortChart, X: DimensionRef{Field: "joined", Grain: "month"},
		Series: DimensionRef{Field: "months_in"}, Y: MeasureRef{Field: "member", Aggregate: "count"}}
	if err := b.validateChart("interactive", 0); err != nil {
		t.Fatalf("a plain cohort chart was refused: %v", err)
	}
	b.Series = DimensionRef{}
	if err := b.validateChart("interactive", 0); !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), "needs series") {
		t.Errorf("a cohort chart with no periods: %v", err)
	}
}
