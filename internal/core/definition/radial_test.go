// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for the radial bar chart type.

package definition

import (
	"errors"
	"testing"
)

func TestARadialChartIsOneMeasureByOneCategory(t *testing.T) {
	b := Block{Kind: ChartBlock, Chart: RadialChart, X: DimensionRef{Field: "channel"}, Y: MeasureRef{Field: "revenue"}}
	if err := b.validateChart("interactive", 0); err != nil {
		t.Fatalf("a plain radial chart was refused: %v", err)
	}
	if !RadialChart.Ranked() {
		t.Error("a radial chart's rings are not read largest first")
	}
	b.Series = DimensionRef{Field: "region"}
	if err := b.validateChart("interactive", 0); !errors.Is(err, ErrInvalid) {
		t.Errorf("a radial chart split by a series: %v", err)
	}
}
