// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for heat.go.

package definition

import (
	"errors"
	"strings"
	"testing"
)

func TestATableColoursOnlyItsOwnColumnsOnce(t *testing.T) {
	b := Block{Kind: TableBlock, Columns: []string{"region", "revenue", "margin"},
		Heat: []string{"revenue", "margin"}}
	if err := b.validateShape("interactive", 0); err != nil {
		t.Fatalf("a table colouring two of its columns was refused: %v", err)
	}
	cases := map[string]struct {
		heat, bars []string
		want       string
	}{
		"a column it lacks": {heat: []string{"cost"}, want: "not one of its columns"},
		"one twice":         {heat: []string{"revenue", "revenue"}, want: "twice"},
		"a barred column":   {heat: []string{"revenue"}, bars: []string{"revenue"}, want: "choose one"},
	}
	for name, c := range cases {
		b.Heat, b.Bars = c.heat, c.bars
		if err := b.validateShape("interactive", 0); !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
	chart := Block{Kind: ChartBlock, Chart: BarChart, Heat: []string{"revenue"}}
	if err := chart.validateShape("interactive", 0); !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), "only a table") {
		t.Errorf("a chart with heat: %v", err)
	}
}
