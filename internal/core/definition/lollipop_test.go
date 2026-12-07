// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for the lollipop chart type.

package definition

import (
	"errors"
	"strings"
	"testing"
)

func TestALollipopIsABarChartThatNeverStacks(t *testing.T) {
	b := Block{Kind: ChartBlock, Chart: LollipopChart, X: DimensionRef{Field: "line"},
		Series: DimensionRef{Field: "year"}, Y: MeasureRef{Field: "amount"}}
	if err := b.validateChart("interactive", 0); err != nil {
		t.Fatalf("a lollipop split by year was refused: %v", err)
	}
	b.Stacked = StackedParts
	if err := b.validateChart("interactive", 0); !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), "cannot be") {
		t.Errorf("a stacked lollipop: %v", err)
	}
}
