// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for the density chart type.

package definition

import (
	"errors"
	"strings"
	"testing"
)

func TestADensityReadsEveryRowOfANumber(t *testing.T) {
	b := Block{Kind: ChartBlock, Chart: DensityChart, X: DimensionRef{Field: "region"},
		Y: MeasureRef{Field: "amount"}}
	if err := b.validateChart("interactive", 0); err != nil {
		t.Fatalf("a density by region was refused: %v", err)
	}
	b.Y.Aggregate = "sum"
	if err := b.validateChart("interactive", 0); !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), "no aggregate") {
		t.Errorf("a density of sums: %v", err)
	}
	b.Y = MeasureRef{}
	if err := b.validateChart("interactive", 0); !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), "measures no field") {
		t.Errorf("a density of nothing: %v", err)
	}
	b.Y, b.Series = MeasureRef{Field: "amount"}, DimensionRef{Field: "year"}
	if err := b.validateChart("interactive", 0); !errors.Is(err, ErrInvalid) {
		t.Errorf("a density split by series, which x already does: %v", err)
	}
}
