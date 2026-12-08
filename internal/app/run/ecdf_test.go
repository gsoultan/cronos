// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for package run covering cumulative share charts.

package run_test

import (
	"strings"
	"testing"

	"github.com/gsoultan/cronos/internal/app/run"
	"github.com/gsoultan/cronos/internal/core/document"
)

// England's two depots rise to a half at the smaller and all at the larger;
// the share stands up the left in quarters and the line runs edge to edge.
func TestACumulativeShareRisesARowAtATime(t *testing.T) {
	b := draw(t, `- kind: chart
  chart: ecdf
  title: Depot sizes by region
  x: {field: region}
  y: {field: parcels}`)
	if len(b.Spreads) != 2 || b.XAxis == nil || b.YAxis == nil || b.YAxis.Max != 1 {
		t.Fatalf("spreads %+v, y %+v", b.Spreads, b.YAxis)
	}
	e := b.Spreads[0]
	if len(e.Rises) != 2 || e.Rises[0].To != 300 || e.Rises[0].Share != 0.5 || e.Rises[1].Share != 1 || e.Curve != nil || e.Dots != nil {
		t.Errorf("England %+v", e)
	}
	if len(b.YAxis.Ticks) != 5 || b.YAxis.Ticks[2].Label != "50%" {
		t.Errorf("share ticks %+v", b.YAxis.Ticks)
	}
	c := run.Printable(run.View{Blocks: []run.Block{b}})[0]
	var lines []document.Mark
	for _, m := range c.Marks {
		if m.Kind == document.LineMark && m.Tone != "neutral" {
			lines = append(lines, m)
		}
	}
	if len(lines) != 2 || len(c.Ticks) != 5 || len(c.Keys) != 2 {
		t.Fatalf("%d lines, %d ticks, keys %+v", len(lines), len(c.Ticks), c.Keys)
	}
	p := lines[0].Points
	if p[0] != [2]float64{0, 1} || p[len(p)-1][0] != 1 || p[len(p)-1][1] != 0 {
		t.Errorf("England's line %v, want it from the bottom-left edge to the top-right", p)
	}
}

// The number's own format is the scale along the bottom's; the share up the
// left stays a share, not pounds.
func TestACumulativeShareKeepsItsShareScale(t *testing.T) {
	b := draw(t, `- kind: chart
  chart: ecdf
  title: Depot costs
  y: {field: cost}`)
	if b.YAxis == nil || b.YAxis.Ticks[2].Label != "50%" {
		t.Fatalf("share ticks %+v", b.YAxis)
	}
	if b.XAxis == nil || len(b.XAxis.Ticks) == 0 || !strings.HasPrefix(b.XAxis.Ticks[1].Label, "£") {
		t.Errorf("cost ticks %+v, want pounds", b.XAxis)
	}
}
