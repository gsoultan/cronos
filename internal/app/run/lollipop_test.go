// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for printlollipop.go.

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
A lollipop is a bar chart drawn with less ink: a stem from nothing and a dot
at the value, the figure past the dot.
*/

func drawLollipop(t *testing.T) run.Block {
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
          chart: lollipop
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

func TestALollipopReadsAsABarChartDoes(t *testing.T) {
	b := drawLollipop(t)
	if b.Chart != "lollipop" || len(b.Series) != 3 {
		t.Fatalf("chart %q with %d bars", b.Chart, len(b.Series))
	}
	// A ranking, largest first, though the table holds them otherwise.
	for i, want := range []string{"Wool", "Linen", "Silk"} {
		if b.Series[i].Label != want {
			t.Errorf("bar %d is %q, want %q", i, b.Series[i].Label, want)
		}
	}
}

func TestALollipopPrintsAStemAndADotACategory(t *testing.T) {
	c := run.Printable(run.View{Blocks: []run.Block{drawLollipop(t)}})[0]
	dots := marksOf(c, document.DotMark)
	if len(dots) != 3 {
		t.Fatalf("%d dots", len(dots))
	}
	// Three stems and the line at nothing, because one value is below it.
	if lines := marksOf(c, document.LineMark); len(lines) != 4 {
		t.Errorf("%d lines", len(lines))
	}
	if len(marksOf(c, document.RectMark)) != 0 {
		t.Error("a lollipop drew a solid bar")
	}
	// The loss's dot is left of nothing, and its figure left of the dot.
	var loss document.Mark
	for _, d := range dots {
		if d.Label == "Silk" {
			loss = d
		}
	}
	said := false
	for _, m := range marksOf(c, document.TextMark) {
		if m.Label != loss.Value {
			continue
		}
		said = true
		if m.X >= loss.X-loss.W || m.Anchor != document.EndAnchor {
			t.Errorf("the loss's figure %+v sits on its dot %+v", m, loss)
		}
	}
	if !said || loss.Value == "" {
		t.Errorf("the loss's figure %q is not printed", loss.Value)
	}
	for _, d := range dots {
		if d.Label != "Silk" && d.X <= loss.X {
			t.Errorf("a gain %+v is not right of the loss %+v", d, loss)
		}
	}
}
