// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for the dot plot chart type.

package definition

import "testing"

func TestADotPlotBinsANumberAndCountsItsRows(t *testing.T) {
	b := Block{Kind: ChartBlock, Chart: DotplotChart, X: DimensionRef{Field: "tenure"}, Bins: 30}
	if err := b.validateChart("interactive", 0); err != nil {
		t.Fatalf("a dot plot of tenure in thirty bins was refused: %v", err)
	}
	if !DotplotChart.Binned() || !DotplotChart.Distributes() {
		t.Error("a dot plot bins its number as a histogram does")
	}
	b.Y = MeasureRef{Field: "salary", Aggregate: "sum"}
	if b.validateChart("interactive", 0) == nil {
		t.Error("a dot plot of summed salaries was let through")
	}
}
