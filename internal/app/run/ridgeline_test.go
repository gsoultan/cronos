// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for package run covering ridgeline charts.

package run_test

import (
	"testing"

	"github.com/gsoultan/cronos/internal/app/run"
	"github.com/gsoultan/cronos/internal/core/document"
)

// A ridgeline reads what a density reads; on paper each category takes a
// row of its own, named down the left, and there is no key.
func TestARidgelinePrintsARowACategory(t *testing.T) {
	b := draw(t, `- kind: chart
  chart: ridgeline
  title: Depot sizes by region
  x: {field: region}
  y: {field: parcels}`)
	if len(b.Spreads) != 2 || b.XAxis == nil || b.YAxis != nil {
		t.Fatalf("spreads %d, scales %+v %+v", len(b.Spreads), b.XAxis, b.YAxis)
	}
	c := run.Printable(run.View{Blocks: []run.Block{b}})[0]
	if len(c.Keys) != 0 || len(c.Ticks) != 2 || c.Ticks[0].Label != "England" || c.Ticks[0].At <= c.Ticks[1].At {
		t.Errorf("keys %+v, names %+v — want England above Scotland and no key", c.Keys, c.Ticks)
	}
	floors := map[float64]bool{}
	for _, m := range c.Marks {
		if m.Kind == document.PolyMark {
			floors[m.Points[0][1]] = true
		}
	}
	if len(floors) != 2 {
		t.Errorf("the curves stand on %d floors, want a row each", len(floors))
	}
}
