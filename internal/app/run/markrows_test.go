// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for markrows.go.

package run_test

import (
	"context"
	"errors"
	"testing"

	"github.com/gsoultan/cronos/internal/app/run"
	"github.com/gsoultan/cronos/internal/core/definition"
	"github.com/gsoultan/cronos/internal/core/query"
)

func label(s string) *string { return &s }

func rowsBehind(t *testing.T, s *run.Service, rep definition.Report, req run.RowsRequest, who string) run.MarkRows {
	t.Helper()
	if req.Params == nil {
		req.Params = map[string]any{"from": "2026-01-01"}
	}
	got, err := s.RowsBehind(context.Background(), rep, req, customer(who))
	if err != nil {
		t.Fatalf("rows: %v", err)
	}
	return got
}

// A chart whose dimensions a label can be read back from says its marks open
// the rows behind them, and which block it is; one bucketed by a day with no
// year in its label does not.
func TestAChartSaysItsMarksOpenTheirRows(t *testing.T) {
	s, rep := pickedSetup(t)
	v := render(t, s, rep, run.Request{}, customer("c-1"))

	if d := v.Blocks[1].Drill; d == nil || d.Block != 1 || len(d.On) != 2 || d.Output != "interactive" {
		t.Errorf("drill = %+v, want block 1 on x and series", d)
	}
	if d := v.Blocks[2].Drill; d == nil || len(d.On) != 1 || d.On[0] != "x" {
		t.Errorf("a customer is text, so it drills with no filter bound: %+v", d)
	}
	if v.Blocks[3].Drill != nil {
		t.Errorf("a day bucket has no year to read back: %+v", v.Blocks[3].Drill)
	}
	if v.Blocks[0].Drill != nil {
		t.Error("a stat has no marks")
	}
}

// A month's bar opens that month's rows, and a stacked part the rows of its
// month and its series — with the dataset's shown fields and not its hidden
// ones.
func TestAMarkOpensTheRowsBehindIt(t *testing.T) {
	s, rep := pickedSetup(t)
	july := rowsBehind(t, s, rep, run.RowsRequest{Block: 1, X: label("Jul 2026")}, "c-1")
	if len(july.Rows) != 2 || july.Title != "Jul 2026" {
		t.Errorf("July = %q, %d rows, want c-1's two", july.Title, len(july.Rows))
	}
	for _, c := range july.Columns {
		if c.Label == "customer_id" || c.Label == "id" {
			t.Errorf("a hidden field was shown: %v", c)
		}
	}
	part := rowsBehind(t, s, rep, run.RowsRequest{Block: 1, X: label("Jul 2026"), Series: label("overdue")}, "c-1")
	if len(part.Rows) != 1 || part.Title != "Jul 2026 · overdue" {
		t.Errorf("July overdue = %q %v, want one row", part.Title, part.Rows)
	}
}

// The rows behind a mark are read under the reader's scope like every other
// read: another customer asking for the same month sees only their own.
func TestAnotherReaderSeesOnlyTheirOwnRowsBehindAMark(t *testing.T) {
	s, rep := pickedSetup(t)
	theirs := rowsBehind(t, s, rep, run.RowsRequest{Block: 2, X: label("Aurora Freight")}, "c-2")
	if len(theirs.Rows) != 0 {
		t.Errorf("c-2 read c-1's rows behind a bar: %v", theirs.Rows)
	}
	mine := rowsBehind(t, s, rep, run.RowsRequest{Block: 2, X: label("Aurora Freight")}, "c-1")
	if len(mine.Rows) != 3 {
		t.Errorf("c-1 = %d rows, want 3", len(mine.Rows))
	}
}

// The rows are the chart's: under the report's other filters, and not under
// the chart's own pick, which it is drawn whole despite — so a bar the pick
// leaves standing opens its own rows rather than none.
func TestAMarksRowsFollowTheFiltersItsChartWasDrawnWith(t *testing.T) {
	s, rep := pickedSetup(t)
	paid := map[string]query.FilterValue{"status": {Op: query.In, Values: []any{"paid"}}}
	sent := rowsBehind(t, s, rep, run.RowsRequest{Request: run.Request{Filters: paid}, Block: 1,
		X: label("Jul 2026"), Series: label("sent")}, "c-1")
	if len(sent.Rows) != 1 {
		t.Errorf("sent in July under a status pick = %d rows, want 1", len(sent.Rows))
	}
	aug := map[string]query.FilterValue{"period": {Op: query.Between, Values: []any{"2026-08-01", "2026-08-31"}}}
	byCustomer := rowsBehind(t, s, rep, run.RowsRequest{Request: run.Request{Filters: aug}, Block: 2,
		X: label("Aurora Freight")}, "c-1")
	if len(byCustomer.Rows) != 1 {
		t.Errorf("Aurora in August = %d rows, want 1 — the period narrows a chart it does not pick", len(byCustomer.Rows))
	}
}

func TestRowsAreRefusedForWhatIsNotAMark(t *testing.T) {
	s, rep := pickedSetup(t)
	params := map[string]any{"from": "2026-01-01"}
	for name, req := range map[string]run.RowsRequest{
		"a stat":           {Block: 0, X: label("x")},
		"no block":         {Block: 9, X: label("x")},
		"no label":         {Block: 1},
		"not a month":      {Block: 1, X: label("July")},
		"a page":           {Request: run.Request{Output: "pdf"}, Block: 1, X: label("Jul 2026")},
		"a day of no year": {Block: 3, X: label("4 Jul")},
	} {
		req.Params = params
		if _, err := s.RowsBehind(context.Background(), rep, req, customer("c-1")); !errors.Is(err, run.ErrNotAMark) {
			t.Errorf("%s: err = %v, want ErrNotAMark", name, err)
		}
	}
}
