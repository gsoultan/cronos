// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for the slope chart type.

package definition

import (
	"errors"
	"strings"
	"testing"
)

func TestASlopeChartNeedsTheSeriesItCompares(t *testing.T) {
	b := Block{Kind: ChartBlock, Chart: SlopeChart, X: DimensionRef{Field: "ordered_at", Grain: "year"},
		Series: DimensionRef{Field: "region"}, Y: MeasureRef{Field: "revenue"}}
	if err := b.validateChart("interactive", 0); err != nil {
		t.Fatalf("a plain slope chart was refused: %v", err)
	}
	b.Series = DimensionRef{}
	if err := b.validateChart("interactive", 0); !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), "needs series") {
		t.Errorf("a slope chart of nothing to compare: %v", err)
	}
}
