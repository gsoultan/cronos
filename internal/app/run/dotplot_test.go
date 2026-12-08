// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for package run covering dot plots.

package run_test

import (
	"testing"

	"github.com/gsoultan/cronos/internal/app/run"
	"github.com/gsoultan/cronos/internal/core/document"
)

// Three depots, three dots: a dot a row, in bins along the number's own
// scale, with nothing up the side to read a count from.
func TestADotPlotStacksADotARow(t *testing.T) {
	b := draw(t, `- kind: chart
  chart: dotplot
  title: Depot sizes
  x: {field: parcels}`)
	if len(b.Bins) == 0 || b.XAxis == nil || b.YAxis != nil || b.PerDot != 1 {
		t.Fatalf("bins %+v, y %+v, a dot %d rows", b.Bins, b.YAxis, b.PerDot)
	}
	c := run.Printable(run.View{Blocks: []run.Block{b}})[0]
	dots := 0
	for _, m := range c.Marks {
		if m.Kind == document.DotMark {
			dots++
		}
	}
	if dots != 3 || len(c.Keys) != 0 {
		t.Errorf("%d dots, keys %+v; want three and no key", dots, c.Keys)
	}
}

// Past twenty in the fullest bin a dot stands for a round number of rows,
// and a bin of one row still shows.
func TestADotPlotTalliesWhereThereAreTooMany(t *testing.T) {
	for _, c := range []struct {
		most float64
		each int
	}{{20, 1}, {21, 2}, {95, 5}, {180, 10}, {401, 50}} {
		if got := run.PerDot([]run.Bin{{Value: 3}, {Value: c.most}}); got != c.each {
			t.Errorf("fullest bin %v: a dot is %d rows, want %d", c.most, got, c.each)
		}
	}
	if run.StackOf(1, 10) != 1 || run.StackOf(0, 10) != 0 || run.StackOf(26, 10) != 3 {
		t.Error("a bin's stack rounds to the nearest dot and keeps a lone row")
	}
}
