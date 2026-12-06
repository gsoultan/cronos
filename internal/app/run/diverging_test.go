// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for diverging.go and printdiverging.go.

package run_test

import (
	"context"
	"database/sql"
	"math"
	"strings"
	"testing"

	yamlcodec "github.com/gsoultan/cronos/internal/adapter/codec/yaml"
	sqldriver "github.com/gsoultan/cronos/internal/adapter/driver/sql"
	"github.com/gsoultan/cronos/internal/app/run"
	"github.com/gsoultan/cronos/internal/core/document"
	"github.com/gsoultan/cronos/internal/core/query"
)

/*
A diverging chart is each category's answers as one bar of shares, the
negative half left of a middle line and the positive half right of it.
*/

func drawDiverging(t *testing.T, levels string) run.Block {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err := db.Exec(`
CREATE TABLE answers (question TEXT, answer TEXT);
INSERT INTO answers VALUES
  ('Speed', 'Disagree'), ('Speed', 'Neutral'), ('Speed', 'Agree'), ('Speed', 'Agree'),
  ('Price', 'Disagree'), ('Price', 'Disagree'), ('Price', 'Disagree'), ('Price', 'Agree');`); err != nil {
		t.Fatal(err)
	}
	ds, err := yamlcodec.Loader{}.Dataset([]byte(`
apiVersion: cronos.dev/v1
kind: Dataset
metadata: {name: answers}
spec:
  sources: [{ref: warehouse}]
  query: SELECT question, answer, 1 AS n FROM answers
  fields:
    - {name: question, type: string, role: dimension}
    - {name: answer,   type: string, role: dimension}
    - {name: n,        type: number, role: measure, aggregate: sum}
`))
	if err != nil {
		t.Fatalf("dataset: %v", err)
	}
	rep, err := yamlcodec.Loader{}.Report([]byte(`
apiVersion: cronos.dev/v1
kind: Report
metadata: {name: survey}
spec:
  dataset: answers
  outputs:
    - name: interactive
      renderer: interactive
      layout:
        - kind: chart
          chart: diverging
          title: How we did
          x: {field: question}
          series: {field: answer}
          y: {field: n, aggregate: sum}
          ` + levels + `
`))
	if err != nil {
		t.Fatalf("report: %v", err)
	}
	s := run.New(datasets{"answers": ds}, run.One{Only: run.Engine{
		Executor: sqldriver.NewExecutor(db), Builder: query.NewBuilder(query.SQLite{}),
	}})
	v, err := s.Render(context.Background(), rep, run.Request{}, anyone())
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	return v.Blocks[0]
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestADivergingChartSplitsItsLevelsAtTheMiddle(t *testing.T) {
	b := drawDiverging(t, "levels: [Disagree, Neutral, Agree]")
	if len(b.Levels) != 3 || b.Levels[0].Label != "Disagree" || b.Levels[2].Label != "Agree" {
		t.Fatalf("levels %+v", b.Levels)
	}
	if b.Levels[0].Tone != "div-5" || b.Levels[1].Tone != "neutral" || b.Levels[2].Tone != "div-2" {
		t.Errorf("tones %+v", b.Levels)
	}
	var speed run.Divergence
	for _, d := range b.Divergences {
		if d.Label == "Speed" {
			speed = d
		}
	}
	dis, neu, agr := speed.Parts[0], speed.Parts[1], speed.Parts[2]
	// A quarter disagree, a quarter neutral astride the middle, half agree.
	if !near(neu.From, -0.125) || !near(neu.To, 0.125) || !near(dis.From, -0.375) || !near(dis.To, -0.125) ||
		!near(agr.From, 0.125) || !near(agr.To, 0.625) || agr.Said != "50%" {
		t.Errorf("speed is %+v", speed.Parts)
	}
	// The scale reaches the furthest part on either side, and no further.
	if a := b.XAxis; a == nil || a.Max < 0.625 || a.Min > -0.75 || a.Max > 0.8 {
		t.Errorf("the scale %+v", a)
	}
}

func TestADivergingChartWithoutLevelsTakesThemAsTheySort(t *testing.T) {
	b := drawDiverging(t, "")
	got := []string{}
	for _, l := range b.Levels {
		got = append(got, l.Label)
	}
	if strings.Join(got, ",") != "Agree,Disagree,Neutral" {
		t.Errorf("levels %v", got)
	}
}

func TestADivergingChartPrintsItsPartsEitherSideOfALine(t *testing.T) {
	c := run.Printable(run.View{Blocks: []run.Block{drawDiverging(t, "levels: [Disagree, Neutral, Agree]")}})[0]
	// Price has no neutral answers: five parts, not six.
	if rects := marksOf(c, document.RectMark); len(rects) != 5 {
		t.Errorf("%d parts", len(rects))
	}
	if len(c.Keys) != 3 || c.Keys[1].Label != "Neutral" || !strings.Contains(words(c), "75%") {
		t.Errorf("keys %+v, words %q", c.Keys, words(c))
	}
}
