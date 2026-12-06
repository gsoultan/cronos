// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for quadrants.go.

package definition

import (
	"errors"
	"strings"
	"testing"
)

func TestQuadrantsAreChecked(t *testing.T) {
	half := 0.5
	plot := func(q *Quadrants) Block {
		return Block{Kind: ChartBlock, Chart: ScatterChart, X: DimensionRef{Field: "product"},
			XValue: MeasureRef{Field: "effort"}, Y: MeasureRef{Field: "value"}, Quadrants: q}
	}
	for _, q := range []*Quadrants{{}, {X: &half}, {Labels: []string{"a", "b", "c", "d"}}} {
		if err := plot(q).validateChart("interactive", 0); err != nil {
			t.Errorf("%+v was refused: %v", q, err)
		}
	}
	bar := Block{Kind: ChartBlock, Chart: BarChart, X: DimensionRef{Field: "p"}, Y: MeasureRef{Field: "v"},
		Quadrants: &Quadrants{}}
	for _, c := range []struct {
		b    Block
		says string
	}{
		{plot(&Quadrants{Labels: []string{"a", "b"}}), "want four"},
		{bar, "no second scale"},
	} {
		if err := c.b.validateChart("interactive", 0); !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%v, want it to say %q", err, c.says)
		}
	}
}
