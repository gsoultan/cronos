// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for printbutterfly.go, and a butterfly's two sides read as a dumbbell's.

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
A butterfly is each category as two bars back to back from a column of names:
one metric to the left, the other to the right, on one scale.
*/

func drawButterfly(t *testing.T) run.Block {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err := db.Exec(`
CREATE TABLE staff (band TEXT, women REAL, men REAL);
INSERT INTO staff VALUES ('20–29', 12, 9), ('30–39', 20, 25), ('40–49', 8, 4);`); err != nil {
		t.Fatal(err)
	}
	ds, err := yamlcodec.Loader{}.Dataset([]byte(`
apiVersion: cronos.dev/v1
kind: Dataset
metadata: {name: staff}
spec:
  sources: [{ref: warehouse}]
  query: SELECT band, women, men FROM staff
  fields:
    - {name: band,  type: string, role: dimension}
    - {name: women, type: number, role: measure, aggregate: sum, label: Women}
    - {name: men,   type: number, role: measure, aggregate: sum, label: Men}
`))
	if err != nil {
		t.Fatalf("dataset: %v", err)
	}
	rep, err := yamlcodec.Loader{}.Report([]byte(`
apiVersion: cronos.dev/v1
kind: Report
metadata: {name: pyramid}
spec:
  dataset: staff
  outputs:
    - name: interactive
      renderer: interactive
      layout:
        - kind: chart
          chart: butterfly
          title: Headcount by age
          x: {field: band}
          metrics:
            - {field: women}
            - {field: men}
`))
	if err != nil {
		t.Fatalf("report: %v", err)
	}
	s := run.New(datasets{"staff": ds}, run.One{Only: run.Engine{
		Executor: sqldriver.NewExecutor(db), Builder: query.NewBuilder(query.SQLite{}),
	}})
	v, err := s.Render(context.Background(), rep, run.Request{}, anyone())
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	return v.Blocks[0]
}

func TestAButterflyKeepsItsCategoriesInOrderWithBothSides(t *testing.T) {
	b := drawButterfly(t)
	if len(b.Dumbbells) != 3 || len(b.Ends) != 2 || b.Ends[0] != "Women" || b.Ends[1] != "Men" {
		t.Fatalf("rows %+v, ends %v", b.Dumbbells, b.Ends)
	}
	// Age bands are read in their own order, not largest first.
	for i, want := range []string{"20–29", "30–39", "40–49"} {
		if b.Dumbbells[i].Label != want {
			t.Errorf("row %d is %q, want %q", i, b.Dumbbells[i].Label, want)
		}
	}
	if d := b.Dumbbells[1]; d.From != 20 || d.To != 25 || d.FromSaid != "20" {
		t.Errorf("30–39 reads %+v", d)
	}
}

func TestAButterflyPrintsEachSideFromTheMiddle(t *testing.T) {
	c := run.Printable(run.View{Blocks: []run.Block{drawButterfly(t)}})[0]
	rects := marksOf(c, document.RectMark)
	if len(rects) != 6 {
		t.Fatalf("%d bars", len(rects))
	}
	var left, right []document.Mark
	for _, r := range rects {
		if r.X+r.W <= 0.5 {
			left = append(left, r)
		} else if r.X >= 0.5 {
			right = append(right, r)
		}
	}
	if len(left) != 3 || len(right) != 3 {
		t.Fatalf("%d bars left of the middle and %d right", len(left), len(right))
	}
	// One scale: 25 men is the longest bar, and 20 women shorter than it.
	if left[1].W >= right[1].W || left[1].Tone == right[1].Tone {
		t.Errorf("20 women %+v against 25 men %+v", left[1], right[1])
	}
	if len(c.Keys) != 2 || c.Keys[0].Label != "Women" {
		t.Errorf("keys %+v", c.Keys)
	}
}
