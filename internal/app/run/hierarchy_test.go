// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for hierarchy.go and printhierarchy.go.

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
A tree chart is each category joined to its parent, left to right from the
root, each box with its branch's figure.
*/

func drawTree(t *testing.T, rows string) run.Block {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err := db.Exec(`CREATE TABLE teams (team TEXT, reports_to TEXT, people REAL); INSERT INTO teams VALUES ` + rows); err != nil {
		t.Fatal(err)
	}
	ds, err := yamlcodec.Loader{}.Dataset([]byte(`
apiVersion: cronos.dev/v1
kind: Dataset
metadata: {name: teams}
spec:
  sources: [{ref: warehouse}]
  query: SELECT team, reports_to, people FROM teams
  fields:
    - {name: team,       type: string, role: dimension}
    - {name: reports_to, type: string, role: dimension}
    - {name: people,     type: number, role: measure, aggregate: sum}
`))
	if err != nil {
		t.Fatalf("dataset: %v", err)
	}
	rep, err := yamlcodec.Loader{}.Report([]byte(`
apiVersion: cronos.dev/v1
kind: Report
metadata: {name: org}
spec:
  dataset: teams
  outputs:
    - name: interactive
      renderer: interactive
      layout:
        - kind: chart
          chart: tree
          title: How the company is organised
          x: {field: team}
          series: {field: reports_to}
          y: {field: people}
`))
	if err != nil {
		t.Fatalf("report: %v", err)
	}
	s := run.New(datasets{"teams": ds}, run.One{Only: run.Engine{
		Executor: sqldriver.NewExecutor(db), Builder: query.NewBuilder(query.SQLite{}),
	}})
	v, err := s.Render(context.Background(), rep, run.Request{}, anyone())
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	return v.Blocks[0]
}

// A company of 1 at the top, with Build (2) over Apps (5) and Data (3), and
// Sell (4) with no one under it.
const company = `('Company', NULL, 1), ('Build', 'Company', 2), ('Apps', 'Build', 5),
  ('Data', 'Build', 3), ('Sell', 'Company', 4)`

func TestATreeLaysEachNodeOutBesideItsParent(t *testing.T) {
	b := drawTree(t, company)
	tr := b.Tree
	if tr == nil || len(tr.Nodes) != 5 || tr.Levels != 3 || tr.Rows != 3 {
		t.Fatalf("tree %+v", tr)
	}
	at := map[string]run.TreeNode{}
	for _, n := range tr.Nodes {
		at[n.Label] = n
	}
	// Leaves a row each, in the order they came; a parent midway between
	// its first and last child.
	for label, want := range map[string]struct {
		level int
		row   float64
		total string
	}{
		"Apps": {2, 0, "5"}, "Data": {2, 1, "3"}, "Sell": {1, 2, "4"},
		"Build": {1, 0.5, "10"}, "Company": {0, 1.25, "15"},
	} {
		n := at[label]
		if n.Level != want.level || n.Row != want.row || n.TotalSaid != want.total {
			t.Errorf("%s at level %d row %g total %s, want %+v", label, n.Level, n.Row, n.TotalSaid, want)
		}
	}
	if at["Company"].Parent != "" || at["Apps"].Parent != "Build" || !at["Sell"].Leaf {
		t.Errorf("parents %+v", tr.Nodes)
	}
}

func TestATreeMakesRootsOfOrphansAndLoops(t *testing.T) {
	// Ops reports to someone the filter dropped; A and B report to each other.
	b := drawTree(t, `('Ops', 'Gone', 1), ('A', 'B', 1), ('B', 'A', 1)`)
	roots := 0
	for _, n := range b.Tree.Nodes {
		if n.Parent == "" {
			roots++
		}
	}
	if len(b.Tree.Nodes) != 3 || roots != 2 {
		t.Errorf("%d roots of %+v, want Ops and one of the loop", roots, b.Tree.Nodes)
	}
}

func TestATreePrintsItsBoxesAndLinks(t *testing.T) {
	c := run.Printable(run.View{Blocks: []run.Block{drawTree(t, company)}})[0]
	if boxes := marksOf(c, document.RectMark); len(boxes) != 5 || boxes[0].Tone != "series-1" {
		t.Errorf("boxes %+v", boxes)
	}
	if links := marksOf(c, document.LineMark); len(links) != 4 {
		t.Errorf("%d links, want one a node under the root", len(links))
	}
	if got := words(c); got == "" {
		t.Error("nothing named")
	}
}
