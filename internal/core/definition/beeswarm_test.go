// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for the beeswarm chart type.

package definition

import "testing"

func TestABeeswarmStandsUpItsScale(t *testing.T) {
	b := Block{Kind: ChartBlock, Chart: BeeswarmChart, X: DimensionRef{Field: "location"},
		Y: MeasureRef{Field: "salary"}}
	if err := b.validateChart("interactive", 0); err != nil {
		t.Fatalf("a beeswarm by location was refused: %v", err)
	}
	if !BeeswarmChart.Quantiles() || !BeeswarmChart.Upright() {
		t.Error("a beeswarm is read from quantiles and stands up its scale")
	}
}
