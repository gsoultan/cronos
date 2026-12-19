// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for blockwidth.go.

package definition

import (
	"errors"
	"strings"
	"testing"
)

func TestAChartTakesAFullOrAHalfRow(t *testing.T) {
	for _, w := range []BlockWidth{"", FullWidth, HalfWidth} {
		b := Block{Kind: ChartBlock, Width: w}
		if err := b.validateWidth("interactive", 0); err != nil {
			t.Errorf("width %q was refused: %v", w, err)
		}
	}
	b := Block{Kind: ChartBlock, Width: "wide"}
	if err := b.validateWidth("interactive", 0); !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), "want full or half") {
		t.Errorf("width wide: %v", err)
	}
}

func TestOnlyAChartTakesAWidth(t *testing.T) {
	// A table has its row already; a width on one would read as a promise
	// the viewer does not keep.
	b := Block{Kind: TableBlock, Width: HalfWidth}
	if err := b.validateWidth("interactive", 0); !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), "only a chart") {
		t.Errorf("a half-width table: %v", err)
	}
}
