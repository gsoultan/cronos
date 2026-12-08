// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for package run covering density charts.

package run_test

import (
	"math"
	"testing"

	"github.com/gsoultan/cronos/internal/app/run"
	"github.com/gsoultan/cronos/internal/core/document"
)

// A curve a region over the depots: England's 300 and 1,200, Scotland's one
// 700. Read in the database, ranked as a box plot ranks them.
func TestADensityDrawsACurveACategory(t *testing.T) {
	b := draw(t, `- kind: chart
  chart: density
  title: Depot sizes by region
  x: {field: region}
  y: {field: parcels}`)
	if len(b.Spreads) != 2 || b.XAxis == nil {
		t.Fatalf("spreads %+v, scale %+v", b.Spreads, b.XAxis)
	}
	england, scotland := b.Spreads[0], b.Spreads[1]
	if england.Label != "England" || england.N != 2 || england.Median != 750 || england.Q1 != 300 || england.Q3 != 1200 {
		t.Errorf("England %+v", england)
	}
	if scotland.N != 1 || scotland.Median != 700 || scotland.Said[1] != "700" {
		t.Errorf("Scotland %+v", scotland)
	}
	tallest := 0.0
	for _, s := range b.Spreads {
		if len(s.Curve) != 48 {
			t.Fatalf("%s's curve has %d points, want 48", s.Label, len(s.Curve))
		}
		for _, v := range s.Curve {
			tallest = math.Max(tallest, v)
		}
	}
	if tallest != 1 {
		t.Errorf("the tallest point is %v, want the curves scaled to one", tallest)
	}
	// England's two depots are a curve with two humps, and nothing between
	// them is as thick as either.
	c := england.Curve
	low, mid, high := at(b, c, 300), at(b, c, 750), at(b, c, 1200)
	if mid >= low || mid >= high {
		t.Errorf("England at 300, 750, 1,200: %v %v %v, want two humps", low, mid, high)
	}
	out := marshal(t, b)
	for _, k := range []string{"spreads", "xAxis", "series"} {
		if _, ok := out[k]; !ok {
			t.Errorf("%q is missing from a density's payload: %v", k, keys(out))
		}
	}
}

// at is a curve's value at the step nearest v on the block's scale.
func at(b run.Block, curve []float64, v float64) float64 {
	k := int(math.Round((v - b.XAxis.Min) / (b.XAxis.Max - b.XAxis.Min) * float64(len(curve)-1)))
	return curve[k]
}

// On paper, a wash, a line and a median a category, and a key naming them.
func TestADensityPrints(t *testing.T) {
	b := draw(t, `- kind: chart
  chart: density
  title: Depot sizes by region
  x: {field: region}
  y: {field: parcels}`)
	c := run.Printable(run.View{Blocks: []run.Block{b}})[0]
	polys, lines := 0, 0
	for _, m := range c.Marks {
		switch m.Kind {
		case document.PolyMark:
			polys++
		case document.LineMark:
			lines++
		}
	}
	// A curve and a median a category, and the floor.
	if polys != 2 || lines != 5 || len(c.Keys) != 2 || len(c.XTicks) == 0 {
		t.Errorf("%d washes, %d lines, keys %+v, ticks %+v", polys, lines, c.Keys, c.XTicks)
	}
}
