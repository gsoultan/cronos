// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for mekko.go and printmekko.go.

package run_test

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"testing"

	yamlcodec "github.com/gsoultan/cronos/internal/adapter/codec/yaml"
	sqldriver "github.com/gsoultan/cronos/internal/adapter/driver/sql"
	"github.com/gsoultan/cronos/internal/app/run"
	"github.com/gsoultan/cronos/internal/core/document"
	"github.com/gsoultan/cronos/internal/core/query"
)

/*
A marimekko is a column a category, as wide as its share of the whole, split
down by its series' shares of it.
*/

func drawMekko(t *testing.T, sort string) run.Block {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+t.Name()+fmt.Sprint(len(sort))+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	// Asia 100 of 400, Europe 300; Europe is three quarters online.
	if _, err := db.Exec(`
CREATE TABLE sales (region TEXT, channel TEXT, amount REAL);
INSERT INTO sales VALUES
  ('Asia', 'Online', 50), ('Asia', 'Shops', 50),
  ('Europe', 'Online', 225), ('Europe', 'Shops', 75);`); err != nil {
		t.Fatal(err)
	}
	ds, err := yamlcodec.Loader{}.Dataset([]byte(`
apiVersion: cronos.dev/v1
kind: Dataset
metadata: {name: sales}
spec:
  sources: [{ref: warehouse}]
  query: SELECT region, channel, amount FROM sales
  fields:
    - {name: region,  type: string,  role: dimension}
    - {name: channel, type: string,  role: dimension}
    - {name: amount,  type: decimal, role: measure, aggregate: sum, format: currency, currency: USD}
`))
	if err != nil {
		t.Fatalf("dataset: %v", err)
	}
	rep, err := yamlcodec.Loader{}.Report([]byte(`
apiVersion: cronos.dev/v1
kind: Report
metadata: {name: market}
spec:
  dataset: sales
  outputs:
    - name: interactive
      renderer: interactive
      layout:
        - kind: chart
          chart: marimekko
          title: Who sells where
          x: {field: region}
          series: {field: channel}
          y: {field: amount}
` + sort))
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

func TestAMarimekkoIsColumnsAsWideAsTheirShares(t *testing.T) {
	b := drawMekko(t, "")
	if len(b.Segments) != 2 {
		t.Fatalf("segments %+v", b.Segments)
	}
	eu, asia := b.Segments[0], b.Segments[1]
	// The widest first, unless the author sorted them.
	if eu.Label != "Europe" || eu.Said != "75%" || eu.From != 0 || eu.To != 0.75 || asia.From != 0.75 || asia.To != 1 {
		t.Errorf("columns %+v and %+v", eu, asia)
	}
	if eu.Formatted != "$300" || eu.Parts[0].Formatted != "$225" {
		t.Errorf("not in the measure's format: %+v", eu)
	}
	if eu.Parts[0].Said != "75%" || eu.Parts[1].From != 0.75 || math.Abs(eu.Parts[1].To-1) > 1e-9 {
		t.Errorf("parts %+v", eu.Parts)
	}
	if b := drawMekko(t, "          sort:\n            - {field: region}\n"); b.Segments[0].Label != "Asia" {
		t.Errorf("the author's order was not kept: %s first", b.Segments[0].Label)
	}
}

func TestAMarimekkoPrintsItsPartsAndNames(t *testing.T) {
	c := run.Printable(run.View{Blocks: []run.Block{drawMekko(t, "")}})[0]
	if rects := marksOf(c, document.RectMark); len(rects) != 4 {
		t.Errorf("%d parts", len(rects))
	}
	if len(c.XTicks) != 2 || c.XTicks[0].Label != "Europe 75%" {
		t.Errorf("names %+v", c.XTicks)
	}
	if len(c.Keys) != 2 || c.Keys[0].Label != "Online" {
		t.Errorf("keys %+v", c.Keys)
	}
}
