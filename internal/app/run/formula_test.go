// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for package run covering formula fields.

package run_test

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	yamlcodec "github.com/gsoultan/cronos/internal/adapter/codec/yaml"
	sqldriver "github.com/gsoultan/cronos/internal/adapter/driver/sql"
	"github.com/gsoultan/cronos/internal/app/run"
	"github.com/gsoultan/cronos/internal/core/query"
)

/*
A formula field is worked out from two others. Whole-number columns on
purpose: 7 / 2 divided as integers is 3, and a revenue per order that drops
its fraction is the mistake a formula is most likely to make quietly. Shop b
took no orders, so its revenue per order is no value, not a failed report.
*/

const formulaSchema = `
CREATE TABLE takings (shop TEXT, revenue INTEGER, cost INTEGER, orders INTEGER);
INSERT INTO takings VALUES ('a', 7, 3, 2), ('b', 10, 4, 0);`

const formulaDataset = `
apiVersion: cronos.dev/v1
kind: Dataset
metadata: {name: takings}
spec:
  sources: [{ref: warehouse}]
  query: SELECT shop, revenue, cost, orders FROM takings;
  fields:
    - {name: shop,    type: string, role: dimension}
    - {name: revenue, type: number, role: measure, aggregate: sum}
    - {name: cost,    type: number, role: measure, aggregate: sum}
    - {name: orders,  type: number, role: measure, aggregate: sum}
    - name: margin
      type: number
      role: measure
      aggregate: sum
      formula: {left: revenue, op: subtract, right: cost}
    - name: per_order
      type: decimal
      role: measure
      aggregate: avg
      decimals: 2
      formula: {left: revenue, op: divide, right: orders}
`

func drawFormula(t *testing.T, dataset, layout string) []run.Block {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err := db.Exec(formulaSchema); err != nil {
		t.Fatal(err)
	}
	ds, err := yamlcodec.Loader{}.Dataset([]byte(dataset))
	if err != nil {
		t.Fatalf("dataset: %v", err)
	}
	rep, err := yamlcodec.Loader{}.Report([]byte(`
apiVersion: cronos.dev/v1
kind: Report
metadata: {name: formulas}
spec:
  dataset: takings
  outputs:
    - name: interactive
      renderer: interactive
      layout:
` + indent(layout)))
	if err != nil {
		t.Fatalf("report: %v", err)
	}
	s := run.New(datasets{"takings": ds}, run.One{Only: run.Engine{
		Executor: sqldriver.NewExecutor(db), Builder: query.NewBuilder(query.SQLite{}),
	}})
	v, err := s.Render(context.Background(), rep, run.Request{}, anyone())
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	return v.Blocks
}

// A formula folds like any measure: the margins add up, and the average
// revenue per order skips the shop that took none.
func TestAFormulaFieldFoldsLikeAColumn(t *testing.T) {
	b := drawFormula(t, formulaDataset, `- kind: stat
  value: {field: margin}
- kind: stat
  value: {field: per_order}`)
	for i, want := range []string{"10", "3.50"} {
		if b[i].Value != want {
			t.Errorf("tile %d reads %q, want %q", i, b[i].Value, want)
		}
	}
}

// Row by row, a whole-number division keeps its fraction and a zero divisor
// leaves no value, written as a dash.
func TestAFormulaFieldIsWorkedOutPerRow(t *testing.T) {
	b := drawFormula(t, formulaDataset, `- kind: table
  columns: [shop, margin, per_order]
  sort: [{field: shop}]`)[0]
	want := [][]string{{"a", "4", "3.50"}, {"b", "6", "—"}}
	for i, row := range want {
		for j, w := range row {
			if b.Rows[i][j] != w {
				t.Errorf("row %d column %d reads %q, want %q (%v)", i, j, b.Rows[i][j], w, b.Rows[i])
			}
		}
	}
}

// A query ending in a semicolon draws with no formula, row scope or filter to
// wrap it. Every block puts the query in a subquery, and only those wrappers
// trimmed the semicolon, so a plain dataset written the natural way failed
// every block with a syntax error.
func TestAQueryEndingInASemicolonDraws(t *testing.T) {
	plain := formulaDataset[:strings.Index(formulaDataset, "    - name: margin")]
	b := drawFormula(t, plain, `- kind: stat
  value: {field: revenue}`)
	if b[0].Value != "17" {
		t.Errorf("tile reads %q, want 17", b[0].Value)
	}
}
