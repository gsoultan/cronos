// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for waffle.go and printwaffle.go.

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
A waffle is a hundred squares, each category filling its share of them.
*/

func drawWaffle(t *testing.T) run.Block {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	// A third each, near enough: 334, 333 and 333 of 1,000. Rounding each
	// would fill 99 squares.
	if _, err := db.Exec(`
CREATE TABLE sales (channel TEXT, amount REAL);
INSERT INTO sales VALUES ('Online', 333), ('Shops', 334), ('Wholesale', 333), ('Returns', -50);`); err != nil {
		t.Fatal(err)
	}
	ds, err := yamlcodec.Loader{}.Dataset([]byte(`
apiVersion: cronos.dev/v1
kind: Dataset
metadata: {name: sales}
spec:
  sources: [{ref: warehouse}]
  query: SELECT channel, amount FROM sales
  fields:
    - {name: channel, type: string,  role: dimension}
    - {name: amount,  type: decimal, role: measure, aggregate: sum, format: currency, currency: USD}
`))
	if err != nil {
		t.Fatalf("dataset: %v", err)
	}
	rep, err := yamlcodec.Loader{}.Report([]byte(`
apiVersion: cronos.dev/v1
kind: Report
metadata: {name: split}
spec:
  dataset: sales
  outputs:
    - name: interactive
      renderer: interactive
      layout:
        - kind: chart
          chart: waffle
          title: Where sales come from
          x: {field: channel}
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

func TestAWaffleSharesOutExactlyAHundredSquares(t *testing.T) {
	b := drawWaffle(t)
	total := 0
	for _, s := range b.Squares {
		total += s.Count
	}
	if total != run.WaffleSquares {
		t.Errorf("%d squares filled, want a hundred: %+v", total, b.Squares)
	}
	first := b.Squares[0]
	if first.Label != "Shops" || first.Count != 34 || first.Said != "33%" || first.Formatted != "$334" {
		t.Errorf("the largest first, with its extra square: %+v", first)
	}
	if last := b.Squares[len(b.Squares)-1]; last.Label != "Returns" || last.Count != 0 {
		t.Errorf("a negative takes no squares: %+v", last)
	}
}

func TestAWafflePrintsAHundredSquaresAndAKey(t *testing.T) {
	c := run.Printable(run.View{Blocks: []run.Block{drawWaffle(t)}})[0]
	if rects := marksOf(c, document.RectMark); len(rects) != 100 || !c.Square {
		t.Errorf("%d squares, square %v", len(rects), c.Square)
	}
	if len(c.Keys) != 3 || c.Keys[0].Label != "Shops 33%" {
		t.Errorf("keys %+v", c.Keys)
	}
}
