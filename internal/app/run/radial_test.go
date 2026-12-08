// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for printradial.go.

package run_test

import (
	"context"
	"database/sql"
	"testing"

	yamlcodec "github.com/gsoultan/cronos/internal/adapter/codec/yaml"
	sqldriver "github.com/gsoultan/cronos/internal/adapter/driver/sql"
	"github.com/gsoultan/cronos/internal/app/run"
	"github.com/gsoultan/cronos/internal/core/document"
	"github.com/gsoultan/cronos/internal/core/query"
)

/*
A radial bar chart is a ring a category, the largest outermost, each swept as
far as its value against the largest's three quarters of a turn.
*/

func drawRadial(t *testing.T) run.Block {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err := db.Exec(`
CREATE TABLE margin (line TEXT, amount REAL);
INSERT INTO margin VALUES ('Silk', -15), ('Linen', 25), ('Wool', 40);`); err != nil {
		t.Fatal(err)
	}
	ds, err := yamlcodec.Loader{}.Dataset([]byte(`
apiVersion: cronos.dev/v1
kind: Dataset
metadata: {name: margin}
spec:
  sources: [{ref: warehouse}]
  query: SELECT line, amount FROM margin
  fields:
    - {name: line,   type: string,  role: dimension}
    - {name: amount, type: decimal, role: measure, aggregate: sum, format: currency, currency: USD}
`))
	if err != nil {
		t.Fatalf("dataset: %v", err)
	}
	rep, err := yamlcodec.Loader{}.Report([]byte(`
apiVersion: cronos.dev/v1
kind: Report
metadata: {name: lines}
spec:
  dataset: margin
  outputs:
    - name: interactive
      renderer: interactive
      layout:
        - kind: chart
          chart: radial
          title: Margin by line
          x: {field: line}
          y: {field: amount}
`))
	if err != nil {
		t.Fatalf("report: %v", err)
	}
	s := run.New(datasets{"margin": ds}, run.One{Only: run.Engine{
		Executor: sqldriver.NewExecutor(db), Builder: query.NewBuilder(query.SQLite{}),
	}})
	v, err := s.Render(context.Background(), rep, run.Request{}, anyone())
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	return v.Blocks[0]
}

func TestARadialChartPutsTheLargestRingOutermost(t *testing.T) {
	b := drawRadial(t)
	if b.Chart != "radial" || len(b.Series) != 3 || b.Series[0].Label != "Wool" || b.Series[2].Label != "Silk" {
		t.Fatalf("chart %q with rings %+v", b.Chart, b.Series)
	}
}

func TestARadialChartPrintsATrackAndAnArcARing(t *testing.T) {
	c := run.Printable(run.View{Blocks: []run.Block{drawRadial(t)}})[0]
	if c.Aspect != 1 {
		t.Errorf("a radial chart printed in a box %v wide to its height", c.Aspect)
	}
	var tracks, arcs []document.Mark
	for _, m := range marksOf(c, document.PolyMark) {
		if m.Tone == "neutral-wash" {
			tracks = append(tracks, m)
		} else {
			arcs = append(arcs, m)
		}
	}
	if len(tracks) != 3 || len(arcs) != 3 {
		t.Fatalf("%d tracks and %d arcs", len(tracks), len(arcs))
	}
	// The largest sweeps the whole track; the half-size one about half of it;
	// the loss draws only a sliver rather than running backwards.
	if len(arcs[0].Points) != len(tracks[0].Points) || len(arcs[1].Points) >= len(arcs[0].Points) || len(arcs[2].Points) > 8 {
		t.Errorf("arcs of %d, %d and %d points against a track of %d",
			len(arcs[0].Points), len(arcs[1].Points), len(arcs[2].Points), len(tracks[0].Points))
	}
	for _, m := range marksOf(c, document.TextMark) {
		if m.X >= 0.5 {
			t.Errorf("a label %+v is right of twelve o'clock, on the arcs", m)
		}
	}
}
