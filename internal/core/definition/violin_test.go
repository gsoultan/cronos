// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for the violin chart type.

package definition

import (
	"errors"
	"testing"
)

func TestAViolinReadsAsABoxPlotDoes(t *testing.T) {
	b := Block{Kind: ChartBlock, Chart: ViolinChart, X: DimensionRef{Field: "level"},
		Y: MeasureRef{Field: "salary"}}
	if err := b.validateChart("interactive", 0); err != nil {
		t.Fatalf("a violin by level was refused: %v", err)
	}
	if !ViolinChart.Upright() || DensityChart.Upright() {
		t.Error("a violin stands up its scale and a density lies along it")
	}
	b.Y.Aggregate = "avg"
	if err := b.validateChart("interactive", 0); !errors.Is(err, ErrInvalid) {
		t.Errorf("a violin of averages: %v", err)
	}
}
