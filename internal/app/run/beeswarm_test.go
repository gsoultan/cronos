// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for package run covering beeswarm charts.

package run_test

import (
	"math"
	"testing"

	"github.com/gsoultan/cronos/internal/app/run"
	"github.com/gsoultan/cronos/internal/core/document"
)

// Under a hundred rows a category, a dot is a row: England's two depots and
// Scotland's one, at their own values, and no curve sent.
func TestABeeswarmIsADotARow(t *testing.T) {
	b := draw(t, `- kind: chart
  chart: beeswarm
  title: Depot sizes by region
  x: {field: region}
  y: {field: parcels}`)
	if len(b.Spreads) != 2 || b.YAxis == nil {
		t.Fatalf("spreads %+v", b.Spreads)
	}
	e := b.Spreads[0]
	if len(e.Dots) != 2 || e.Dots[0].At != 300 || e.Dots[1].At != 1200 || e.Dots[0].Rows != 1 || e.Curve != nil {
		t.Errorf("England %+v", e)
	}
	c := run.Printable(run.View{Blocks: []run.Block{b}})[0]
	var dots []document.Mark
	for _, m := range c.Marks {
		if m.Kind == document.DotMark {
			dots = append(dots, m)
		}
	}
	if len(dots) != 3 || len(c.XTicks) != 2 {
		t.Fatalf("%d dots, ticks %+v", len(dots), c.XTicks)
	}
}

// Dots at one value spread out sideways, alternately, and never touch.
func TestASwarmKeepsItsDotsApart(t *testing.T) {
	ys := []float64{10, 10, 10, 10, 10.5}
	xs, ok := run.Swarm(ys, 1, 20)
	if !ok {
		t.Fatal("five dots found no room in forty")
	}
	if xs[0] != 0 || math.Signbit(xs[1]) == math.Signbit(xs[2]) {
		t.Errorf("offsets %v, want the first in the middle and the next either side", xs)
	}
	for i := range ys {
		for j := range i {
			if math.Hypot(xs[i]-xs[j], ys[i]-ys[j]) < 2 {
				t.Errorf("dots %d and %d overlap: %v", i, j, xs)
			}
		}
	}
}
