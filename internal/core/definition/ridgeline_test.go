// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for the ridgeline chart type.

package definition

import "testing"

func TestARidgelineReadsAsADensityDoes(t *testing.T) {
	b := Block{Kind: ChartBlock, Chart: RidgelineChart, X: DimensionRef{Field: "month", Grain: "month"},
		Y: MeasureRef{Field: "hours"}}
	if err := b.validateChart("interactive", 0); err != nil {
		t.Fatalf("a ridgeline by month was refused: %v", err)
	}
	if !RidgelineChart.Quantiles() || RidgelineChart.Upright() {
		t.Error("a ridgeline is read from quantiles and lies along its scale")
	}
}
