// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for the cumulative share chart type.

package definition

import "testing"

func TestACumulativeShareReadsAlongItsScale(t *testing.T) {
	b := Block{Kind: ChartBlock, Chart: EcdfChart, X: DimensionRef{Field: "priority"},
		Y: MeasureRef{Field: "hours"}}
	if err := b.validateChart("interactive", 0); err != nil {
		t.Fatalf("a cumulative share by priority was refused: %v", err)
	}
	if !EcdfChart.Quantiles() || EcdfChart.Upright() {
		t.Error("a cumulative share is read from quantiles along its scale")
	}
	b.Y.Aggregate = "sum"
	if b.validateChart("interactive", 0) == nil {
		t.Error("a cumulative share of a sum was let through")
	}
}
