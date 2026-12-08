// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for slope.go and printslope.go.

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
A slope chart is each series' first period against its last: who grew, who
shrank, and by how much against the others.
*/

func drawSlope(t *testing.T) run.Block {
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
metadata: {name: growth}
spec:
  dataset: sales
  outputs:
    - name: interactive
      renderer: interactive
      layout:
        - kind: chart
          chart: slope
          title: Who grew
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

func TestASlopeChartKeepsTheFirstPeriodAndTheLast(t *testing.T) {
	b := drawSlope(t)
	if len(b.Groups) != 3 {
		t.Fatalf("%d series", len(b.Groups))
	}
	for _, g := range b.Groups {
		if len(g.Bars) != 2 || g.Bars[0].Label != "Q1" || g.Bars[1].Label != "Q3" {
			t.Errorf("%s keeps %+v, want Q1 and Q3", g.Label, g.Bars)
		}
	}
	if b.Groups[0].Label != "Ana" || b.Groups[0].Bars[1].Formatted != "$5" {
		t.Errorf("Ana's last value is not hers, in its format: %+v", b.Groups[0])
	}
}

func TestASlopeChartPrintsRisingAndFallingLines(t *testing.T) {
	c := run.Printable(run.View{Blocks: []run.Block{drawSlope(t)}})[0]
	tones := map[string]int{}
	for _, m := range marksOf(c, document.LineMark) {
		tones[m.Tone]++
	}
	// Two rules, Ana and Bo falling, Cy rising.
	if tones["neutral"] != 2 || tones["down"] != 2 || tones["up"] != 1 {
		t.Errorf("line tones %v", tones)
	}
	if dots := marksOf(c, document.DotMark); len(dots) != 6 {
		t.Errorf("%d dots", len(dots))
	}
	if len(c.XTicks) != 2 || c.XTicks[0].Label != "Q1" || c.XTicks[1].Label != "Q3" {
		t.Errorf("ticks %+v", c.XTicks)
	}
	// Bo and Cy end level with each other in Q2 but not Q3; their Q1 labels
	// are 10 apart in value, and every label on a side keeps a lane clear.
	var right []float64
	for _, m := range marksOf(c, document.TextMark) {
		if m.Anchor == document.StartAnchor && m.Strong {
			right = append(right, m.Y)
		}
	}
	for i := range right {
		for j := i + 1; j < len(right); j++ {
			if d := right[i] - right[j]; d > -0.05 && d < 0.05 {
				t.Errorf("two labels on the right overlap: %v", right)
			}
		}
	}
}
