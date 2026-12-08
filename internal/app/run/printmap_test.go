// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for printmap.go.

package run

import (
	"fmt"
	"strings"
	"testing"

	"github.com/gsoultan/cronos/internal/core/document"
)

// square is a closed subpath in world units, as geoPath writes one.
func square(x0, y0, x1, y1 float64) string {
	return fmt.Sprintf("M%g %gL%g %gL%g %gL%g %gZ", x0, y0, x1, y0, x1, y1, x0, y1)
}

// painted is the order paper sees the areas in: each mark's label, or
// "paper" for a hole cut back out.
func painted(c document.Chart) string {
	var out []string
	for _, m := range c.Marks {
		if m.Tone == "paper" {
			out = append(out, "paper")
			continue
		}
		out = append(out, m.Label)
	}
	return strings.Join(out, " ")
}

// A lake inside a region is cut out in paper white after the region; an
// island in that lake has to be painted after the lake, or the lake paints it
// out. Each shape's holes went after all of its fills, and the island went
// with them.
func TestAnIslandInALakeIsStillOnPaper(t *testing.T) {
	var c document.Chart
	printMap(&c, &GeoMap{
		Bounds: Bounds{MaxX: 1, MaxY: 1},
		Layers: []string{"polygon"},
		Shapes: []Shape{{
			Label: "Region",
			Path:  square(0.1, 0.1, 0.9, 0.9) + square(0.3, 0.3, 0.7, 0.7) + square(0.45, 0.45, 0.55, 0.55),
		}},
	})
	if got := painted(c); got != "Region paper Region" {
		t.Errorf("painted %q, want the region, its lake, then the island in the lake", got)
	}
}

// An exclave of one region inside a hole of another is painted after that
// hole. Shapes went largest first, so an exclave belonging to a region that
// is large elsewhere was painted first — and whited out by the hole around it.
func TestAnExclaveInAnotherRegionsHoleIsStillOnPaper(t *testing.T) {
	var c document.Chart
	printMap(&c, &GeoMap{
		Bounds: Bounds{MaxX: 1, MaxY: 1},
		Layers: []string{"polygon"},
		Shapes: []Shape{
			{Label: "Host", Path: square(0.1, 0.1, 0.5, 0.5) + square(0.2, 0.2, 0.4, 0.4)},
			// Its main part far away makes its box the larger of the two.
			{Label: "Exclave", Path: square(0.25, 0.25, 0.35, 0.35) + square(0.6, 0.05, 0.95, 0.95)},
		},
	})
	got := painted(c)
	hole := strings.Index(got, "paper")
	last := strings.LastIndex(got, "Exclave")
	if hole < 0 || last < hole {
		t.Errorf("painted %q, want the exclave's piece after the hole it sits in", got)
	}
}

// A large map on paper is its cells, a dot each, sized by the share of the
// busiest cell's places — and a lone place keeps its own name.
func TestALargeMapPrintsItsCells(t *testing.T) {
	var c document.Chart
	printMap(&c, &GeoMap{
		Bounds: Bounds{MaxX: 1, MaxY: 1},
		Layers: []string{"scatter"},
		Cells: &Cells{Size: 0.25, X: []float64{0.2, 0.7}, Y: []float64{0.3, 0.8},
			N: []int{400, 1}, V: []float64{812, 3}, L: []string{"", "Depot 7"}},
	})
	if len(c.Marks) != 2 {
		t.Fatalf("%d marks for two cells", len(c.Marks))
	}
	busy, lone := c.Marks[0], c.Marks[1]
	if busy.Label != "400 locations" || lone.Label != "Depot 7" {
		t.Errorf("labels %q and %q", busy.Label, lone.Label)
	}
	if busy.W <= lone.W {
		t.Errorf("four hundred places print no larger than one: %v vs %v", busy.W, lone.W)
	}
}

// Over the deployment's own tiles a printed map carries them as its backdrop,
// shades its regions as the screen does over the same tiles, leaves a lake
// for the tiles to show rather than painting it white, and credits the tiles.
func TestAMapOverItsOwnTilesPrintsThemBehindItsMarks(t *testing.T) {
	var c document.Chart
	tiles := &Backdrop{Image: []byte("jpeg"), Attribution: "© OpenMapTiles © OpenStreetMap contributors"}
	printMap(&c, &GeoMap{
		Bounds:   Bounds{MaxX: 1, MaxY: 1},
		Layers:   []string{"polygon"},
		Partial:  "Drawn from the first 5,000 rows.",
		backdrop: tiles,
		Shapes: []Shape{{
			Label: "Region",
			Path:  square(0.1, 0.1, 0.9, 0.9) + square(0.3, 0.3, 0.7, 0.7),
		}},
	})
	if string(c.Backdrop) != "jpeg" {
		t.Fatalf("backdrop = %q", c.Backdrop)
	}
	if got := painted(c); strings.Contains(got, "paper") {
		t.Errorf("painted %q: a hole over tiles is a white lake", got)
	}
	for _, m := range c.Marks {
		if m.Opacity != tiledShade {
			t.Errorf("a region's shade covers %g of the tiles, want %g", m.Opacity, tiledShade)
		}
	}
	if !strings.HasPrefix(c.Note, "Drawn from the first 5,000 rows.") ||
		!strings.HasSuffix(c.Note, "Map: "+tiles.Attribution) {
		t.Errorf("note = %q, want the partial line and the tiles' credit", c.Note)
	}
}

// Without tiles nothing changes: opaque fills, holes in paper white, no credit.
func TestAMapWithoutTilesPrintsAsItDid(t *testing.T) {
	var c document.Chart
	printMap(&c, &GeoMap{
		Bounds: Bounds{MaxX: 1, MaxY: 1},
		Layers: []string{"polygon"},
		Shapes: []Shape{{Label: "Region", Path: square(0.1, 0.1, 0.9, 0.9) + square(0.3, 0.3, 0.7, 0.7)}},
	})
	if c.Backdrop != nil || c.Note != "" {
		t.Errorf("backdrop = %q, note = %q", c.Backdrop, c.Note)
	}
	for _, m := range c.Marks {
		if m.Opacity != 0 {
			t.Errorf("opacity = %g over paper", m.Opacity)
		}
	}
	if got := painted(c); got != "Region paper" {
		t.Errorf("painted %q", got)
	}
}
