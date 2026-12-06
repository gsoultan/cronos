// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for bump.go and printbump.go.

package run_test

import (
	"context"
	"database/sql"
	"slices"
	"testing"

	yamlcodec "github.com/gsoultan/cronos/internal/adapter/codec/yaml"
	sqldriver "github.com/gsoultan/cronos/internal/adapter/driver/sql"
	"github.com/gsoultan/cronos/internal/app/run"
	"github.com/gsoultan/cronos/internal/core/document"
	"github.com/gsoultan/cronos/internal/core/query"
)

/*
A bump chart is each series' place in each bucket, first at the top: who led
when, and who overtook whom.
*/

func drawBump(t *testing.T) run.Block {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err := db.Exec(`
CREATE TABLE sales (q TEXT, rep TEXT, amount REAL);
INSERT INTO sales VALUES
  ('Q1', 'Ana', 30), ('Q1', 'Bo', 20), ('Q1', 'Cy', 10),
  ('Q2', 'Ana', 10), ('Q2', 'Bo', 25), ('Q2', 'Cy', 25),
  ('Q3', 'Ana', 5),  ('Q3', 'Bo', 1),  ('Q3', 'Cy', 40);`); err != nil {
		t.Fatal(err)
	}
	ds, err := yamlcodec.Loader{}.Dataset([]byte(`
apiVersion: cronos.dev/v1
kind: Dataset
metadata: {name: sales}
spec:
  sources: [{ref: warehouse}]
  query: SELECT q, rep, amount FROM sales
  fields:
    - {name: q,      type: string,  role: dimension}
    - {name: rep,    type: string,  role: dimension}
    - {name: amount, type: decimal, role: measure, aggregate: sum, format: currency, currency: USD}
`))
	if err != nil {
		t.Fatalf("dataset: %v", err)
	}
	rep, err := yamlcodec.Loader{}.Report([]byte(`
apiVersion: cronos.dev/v1
kind: Report
metadata: {name: league}
spec:
  dataset: sales
  outputs:
    - name: interactive
      renderer: interactive
      layout:
        - kind: chart
          chart: bump
          title: Who led
          x: {field: q}
          series: {field: rep}
          y: {field: amount}
`))
	if err != nil {
		t.Fatalf("report: %v", err)
	}
	s := run.New(datasets{"sales": ds}, run.One{Only: run.Engine{
		Executor: sqldriver.NewExecutor(db), Builder: query.NewBuilder(query.SQLite{}),
	}})
	v, err := s.Render(context.Background(), rep, run.Request{}, anyone())
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	return v.Blocks[0]
}

func TestABumpChartRanksEachSeriesInEachBucket(t *testing.T) {
	b := drawBump(t)
	ranks := map[string][]int{}
	for _, g := range b.Groups {
		ranks[g.Label] = g.Ranks
	}
	// A tie in Q2 keeps the order the series sort in: Bo before Cy.
	for name, want := range map[string][]int{"Ana": {1, 3, 2}, "Bo": {2, 1, 3}, "Cy": {3, 2, 1}} {
		if !slices.Equal(ranks[name], want) {
			t.Errorf("%s ranks %v, want %v", name, ranks[name], want)
		}
	}
	if b.Groups[0].Bars[0].Formatted != "$30" {
		t.Errorf("the values are not in their format: %+v", b.Groups[0].Bars[0])
	}
}

func TestABumpChartPrintsALineASeriesAndItsPlaces(t *testing.T) {
	c := run.Printable(run.View{Blocks: []run.Block{drawBump(t)}})[0]
	if lines := marksOf(c, document.LineMark); len(lines) != 3 {
		t.Errorf("%d lines", len(lines))
	}
	dots := marksOf(c, document.DotMark)
	if len(dots) != 9 {
		t.Fatalf("%d dots", len(dots))
	}
	// Ana led Q1, so her first dot is the highest on the page.
	for _, d := range dots[1:] {
		if dots[0].Label != "Ana · Q1" || d.Y < dots[0].Y {
			t.Errorf("first place is not on top: %+v against %+v", dots[0], d)
		}
	}
	if len(c.XTicks) != 3 || c.XTicks[0].Label != "Q1" {
		t.Errorf("ticks %+v", c.XTicks)
	}
}
