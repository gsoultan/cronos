// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for cohort.go.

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
A cohort chart is a retention triangle: a row per intake, a column per period
since, each cell the share of the intake still there.
*/

func drawCohort(t *testing.T) run.Block {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	// January takes 4 members, who fall to 2 and then 1; February takes 2,
	// who fall to 1 and have had no third month yet; March takes 5. Period
	// 10 sorts before 2 as text, and has to come after it.
	if _, err := db.Exec(`
CREATE TABLE stays (joined TEXT, months_in INTEGER, member INTEGER);
INSERT INTO stays VALUES
  ('Jan', 0, 1), ('Jan', 0, 2), ('Jan', 0, 3), ('Jan', 0, 4),
  ('Jan', 1, 1), ('Jan', 1, 2), ('Jan', 2, 1), ('Jan', 10, 1),
  ('Feb', 0, 5), ('Feb', 0, 6), ('Feb', 1, 5),
  ('Mar', 0, 7), ('Mar', 0, 8), ('Mar', 0, 9), ('Mar', 0, 10), ('Mar', 0, 11);`); err != nil {
		t.Fatal(err)
	}
	ds, err := yamlcodec.Loader{}.Dataset([]byte(`
apiVersion: cronos.dev/v1
kind: Dataset
metadata: {name: stays}
spec:
  sources: [{ref: warehouse}]
  query: SELECT joined, months_in, member FROM stays
  fields:
    - {name: joined,    type: string, role: dimension}
    - {name: months_in, type: number, role: dimension}
    - {name: member,    type: number, role: measure, aggregate: count}
`))
	if err != nil {
		t.Fatalf("dataset: %v", err)
	}
	rep, err := yamlcodec.Loader{}.Report([]byte(`
apiVersion: cronos.dev/v1
kind: Report
metadata: {name: retention}
spec:
  dataset: stays
  outputs:
    - name: interactive
      renderer: interactive
      layout:
        - kind: chart
          chart: cohort
          title: Who stayed
          x: {field: joined}
          series: {field: months_in}
          y: {field: member, aggregate: count}
          sort:
            - {field: joined, dir: desc}
`))
	if err != nil {
		t.Fatalf("report: %v", err)
	}
	s := run.New(datasets{"stays": ds}, run.One{Only: run.Engine{
		Executor: sqldriver.NewExecutor(db), Builder: query.NewBuilder(query.SQLite{}),
	}})
	v, err := s.Render(context.Background(), rep, run.Request{}, anyone())
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	return v.Blocks[0]
}

func TestACohortChartIsEachIntakeAsAShareOfItsFirstPeriod(t *testing.T) {
	b := drawCohort(t)
	if !slices.Equal(b.HeatColumns, []string{"0", "1", "2", "10"}) {
		t.Errorf("periods %v, want them in their numbers' order", b.HeatColumns)
	}
	got := map[string][]string{}
	for _, c := range b.Cells {
		said := c.Formatted
		if c.Empty {
			said = "-"
		}
		got[c.Row] = append(got[c.Row], said)
	}
	for cohort, want := range map[string][]string{
		"Jan": {"4", "50%", "25%", "25%"},
		"Feb": {"2", "50%", "-", "-"},
		"Mar": {"5", "-", "-", "-"},
	} {
		if !slices.Equal(got[cohort], want) {
			t.Errorf("%s reads %v, want %v", cohort, got[cohort], want)
		}
	}
	// In the order the author sorted them, which for these names is by name.
	if !slices.Equal(b.HeatRows, []string{"Mar", "Jan", "Feb"}) {
		t.Errorf("cohorts %v", b.HeatRows)
	}
	// A size is shaded as the whole, and a half as a half.
	jan := b.Cells[4:]
	if jan[0].Step != run.RampSteps-1 || jan[1].Step != run.RampSteps/2 {
		t.Errorf("shades %d and %d", jan[0].Step, jan[1].Step)
	}
}

func TestACohortChartPrintsItsTriangle(t *testing.T) {
	c := run.Printable(run.View{Blocks: []run.Block{drawCohort(t)}})[0]
	// Jan's four, Feb's two and Mar's one; the months not lived are blank.
	if rects := marksOf(c, document.RectMark); len(rects) != 7 {
		t.Errorf("%d cells, want the seven any cohort reached", len(rects))
	}
	if len(c.XTicks) != 4 || c.XTicks[3].Label != "10" {
		t.Errorf("ticks %+v", c.XTicks)
	}
}
