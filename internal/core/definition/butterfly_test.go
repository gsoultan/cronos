// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for the butterfly chart type.

package definition

import (
	"errors"
	"strings"
	"testing"
)

func TestAButterflyReadsExactlyTwoMetrics(t *testing.T) {
	b := Block{Kind: ChartBlock, Chart: ButterflyChart, X: DimensionRef{Field: "band"},
		Metrics: []Metric{{Field: "women"}, {Field: "men"}}}
	if err := b.validateChart("interactive", 0); err != nil {
		t.Fatalf("a plain butterfly was refused: %v", err)
	}
	b.Metrics = b.Metrics[:1]
	if err := b.validateChart("interactive", 0); !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), "drawn left") {
		t.Errorf("a butterfly with one side: %v", err)
	}
}
