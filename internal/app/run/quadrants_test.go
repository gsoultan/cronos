// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for quadrants.go and printquadrants.go.

package run_test

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	yamlcodec "github.com/gsoultan/cronos/internal/adapter/codec/yaml"
	sqldriver "github.com/gsoultan/cronos/internal/adapter/driver/sql"
	"github.com/gsoultan/cronos/internal/app/run"
	"github.com/gsoultan/cronos/internal/core/document"
	"github.com/gsoultan/cronos/internal/core/query"
)

func drawQuadrants(t *testing.T, quadrants string) run.Block {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err := db.Exec(`
CREATE TABLE products (name TEXT, growth REAL, margin REAL);
INSERT INTO products VALUES ('A', 0.1, 0.2), ('B', 0.3, 0.4), ('C', 0.2, 0.6);`); err != nil {
		t.Fatal(err)
	}
	ds, err := yamlcodec.Loader{}.Dataset([]byte(`
apiVersion: cronos.dev/v1
kind: Dataset
metadata: {name: products}
spec:
  sources: [{ref: warehouse}]
  query: SELECT name, growth, margin FROM products
  fields:
    - {name: name,   type: string,  role: dimension}
    - {name: growth, type: decimal, role: measure, aggregate: avg, format: percent}
    - {name: margin, type: decimal, role: measure, aggregate: avg, format: percent}
`))
	if err != nil {
		t.Fatalf("dataset: %v", err)
	}
	rep, err := yamlcodec.Loader{}.Report([]byte(`
apiVersion: cronos.dev/v1
kind: Report
metadata: {name: portfolio}
spec:
  dataset: products
  outputs:
    - name: interactive
      renderer: interactive
      layout:
        - kind: chart
          chart: scatter
          title: Growth against margin
          x: {field: name}
          xValue: {field: growth}
          y: {field: margin}
          quadrants: ` + quadrants + `
`))
	if err != nil {
		t.Fatalf("report: %v", err)
	}
	s := run.New(datasets{"products": ds}, run.One{Only: run.Engine{
		Executor: sqldriver.NewExecutor(db), Builder: query.NewBuilder(query.SQLite{}),
	}})
	v, err := s.Render(context.Background(), rep, run.Request{}, anyone())
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	return v.Blocks[0]
}

func TestQuadrantsFallAtTheAverageOfTheDots(t *testing.T) {
	b := drawQuadrants(t, "{labels: [Niche, Stars, Problems, Volume]}")
	q := b.Quadrants
	if q == nil || !near(q.X, 0.2) || !near(q.Y, 0.4) {
		t.Fatalf("quadrants %+v", q)
	}
	if q.XSaid != "20%" || q.YSaid != "40%" || len(q.Labels) != 4 {
		t.Errorf("said %q and %q, labels %v", q.XSaid, q.YSaid, q.Labels)
	}
}

func TestAFixedQuadrantLineWidensTheScaleToReachIt(t *testing.T) {
	b := drawQuadrants(t, "{x: 0.5, y: 0.1}")
	if q := b.Quadrants; q == nil || q.X != 0.5 || b.XAxis.Max < 0.5 {
		t.Errorf("quadrants %+v against a scale to %v", b.Quadrants, b.XAxis.Max)
	}
	c := run.Printable(run.View{Blocks: []run.Block{b}})[0]
	if lines := marksOf(c, document.LineMark); len(lines) != 2 || !lines[0].Dash {
		t.Errorf("lines %+v", lines)
	}
}

func TestQuadrantsPrintTheirNamesInTheCorners(t *testing.T) {
	c := run.Printable(run.View{Blocks: []run.Block{drawQuadrants(t, "{labels: [Niche, Stars, Problems, Volume]}")}})[0]
	for _, w := range []string{"Niche", "Stars", "Problems", "Volume"} {
		if !strings.Contains(words(c), w) {
			t.Errorf("%q is not on the page: %q", w, words(c))
		}
	}
}
