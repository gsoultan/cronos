// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for package run covering violin charts.

package run_test

import (
	"testing"

	"github.com/gsoultan/cronos/internal/app/run"
	"github.com/gsoultan/cronos/internal/core/document"
)

// A violin a region, standing up the scale a box plot stands on: the same
// quartiles as the box plot, and a curve to mirror.
func TestAViolinStandsUpItsScale(t *testing.T) {
	b := draw(t, `- kind: chart
  chart: violin
  title: Depot sizes by region
  x: {field: region}
  y: {field: parcels}`)
	if len(b.Spreads) != 2 || b.YAxis == nil || b.XAxis != nil {
		t.Fatalf("spreads %d, scales %+v %+v, want two up the side", len(b.Spreads), b.XAxis, b.YAxis)
	}
	if e := b.Spreads[0]; e.Label != "England" || e.Median != 750 || len(e.Curve) != 48 {
		t.Errorf("England %+v", e)
	}
	out := marshal(t, b)
	if _, ok := out["xAxis"]; ok {
		t.Errorf("a violin's payload carries a bottom scale it does not have: %v", keys(out))
	}
	for _, k := range []string{"spreads", "yAxis"} {
		if _, ok := out[k]; !ok {
			t.Errorf("%q is missing: %v", k, keys(out))
		}
	}
	c := run.Printable(run.View{Blocks: []run.Block{b}})[0]
	polys, dots := 0, 0
	for _, m := range c.Marks {
		switch m.Kind {
		case document.PolyMark:
			polys++
		case document.DotMark:
			dots++
		}
	}
	if polys != 2 || dots != 2 || len(c.XTicks) != 2 || c.XTicks[0].Label != "England" {
		t.Errorf("%d shapes, %d medians, ticks %+v", polys, dots, c.XTicks)
	}
}
