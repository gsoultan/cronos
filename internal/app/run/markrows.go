// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// MarkRows are the rows behind a mark: the dataset's own fields, under every
// filter the chart was drawn with and the mark's own labels.

package run

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/gsoultan/cronos/internal/core/definition"
	"github.com/gsoultan/cronos/internal/core/principal"
	"github.com/gsoultan/cronos/internal/core/query"
	"github.com/gsoultan/cronos/internal/core/workload"
)

// ErrNotAMark means rows were asked of something that is not a chart's mark:
// a block that is not a chart that drills, or a label that is not one of its
// values.
var ErrNotAMark = errors.New("run: not a mark of a chart that drills")

// MarkRowsMost is how many rows a mark's detail shows. A mark can stand for a
// million rows; a reader asking what is behind it wants to read some of them,
// and narrows further — or opens a table — for the rest.
const MarkRowsMost = 100

/*
Drill says a chart's marks open the rows behind them: the block by its place in
the output, as a map's detail names it, and which of its dimensions a mark's
label can be read back into rows by — "x", "series" or both.

A text label is a value as it is. A date's is a bucket, and only one whose
label says its year can be turned back into the days it stands for.
*/
type Drill struct {
	Output string   `json:"output"`
	Block  int      `json:"block"`
	On     []string `json:"on"`
}

// RowsRequest asks for the rows behind one mark of a chart: the report's own
// request, sent again as it was sent to render it, the chart by its place in
// the output, and the labels the mark carries. A label left nil is not
// narrowed by.
type RowsRequest struct {
	Request
	Block  int
	X      *string
	Series *string
}

// MarkRows are the rows behind a mark: the dataset's own fields, under every
// filter the chart was drawn with and the mark's own labels. More says there
// were more than are shown.
type MarkRows struct {
	Title   string     `json:"title"`
	Columns []Column   `json:"columns"`
	Rows    [][]string `json:"rows"`
	More    bool       `json:"more,omitempty"`
}

// drillOn is which of a chart's dimensions a mark's label can be read back
// into rows by.
func drillOn(blk definition.Block, ds definition.Dataset) []string {
	var out []string
	for _, d := range pickDims(blk) {
		if _, _, ok := markFilter(ds, d, ""); ok {
			out = append(out, d.name)
		}
	}
	return out
}

/*
RowsBehind answers a RowsRequest: the chart's dataset, read row by row, under the
filters the chart itself was drawn with — less its own pick, which it is the
control for, so a click on a bar a pick leaves standing answers with that bar's
rows — and narrowed by the mark's labels.

The labels are values, bound like any filter's; the fields they narrow are the
chart's own, from its definition. Row-level security is applied under the read
as under every other, so a mark's rows are never more than its reader could
already see.
*/
func (s *Service) RowsBehind(ctx context.Context, r definition.Report, req RowsRequest,
	pr principal.Principal) (MarkRows, error) {

	ctx = workload.WithReport(ctx, r.Name)
	out, err := pick(r, req.Output)
	if err != nil {
		return MarkRows{}, err
	}
	if out.Renderer != definition.Interactive || req.Block < 0 || req.Block >= len(out.Layout) {
		return MarkRows{}, fmt.Errorf("%w: block %d of output %q", ErrNotAMark, req.Block, out.Name)
	}
	blk := out.Layout[req.Block]
	ds, err := s.datasets.Dataset(ctx, blk.DatasetFor(r.Dataset))
	if err != nil {
		return MarkRows{}, err
	}
	params, err := applyOverrides(r, req.Params)
	if err != nil {
		return MarkRows{}, err
	}
	filters := s.control(ctx, r, out, blk, query.Filters{Defs: r.Filters, Values: req.Filters})
	filters, said, err := narrowedTo(blk, ds, filters, req)
	if err != nil {
		return MarkRows{}, err
	}
	engine, err := s.engines.Engine(ctx, ds)
	if err != nil {
		return MarkRows{}, err
	}
	table := definition.Block{Kind: definition.TableBlock, Title: said,
		Columns: shown(ds), Sort: largestFirst(blk, ds), PageSize: MarkRowsMost + 1}
	b, err := s.run(ctx, table, ds, engine, params, filters, pr)
	if err != nil {
		return MarkRows{}, err
	}
	rows, more := b.Rows, len(b.Rows) > MarkRowsMost
	if more {
		rows = rows[:MarkRowsMost]
	}
	return MarkRows{Title: said, Columns: b.Columns, Rows: nonNilRows(rows), More: more}, nil
}

// narrowedTo adds a filter per label the mark carries, and says what the
// mark is.
func narrowedTo(blk definition.Block, ds definition.Dataset, f query.Filters,
	req RowsRequest) (query.Filters, string, error) {

	labels := map[string]*string{"x": req.X, "series": req.Series}
	defs := append([]definition.Filter(nil), f.Defs...)
	values := make(map[string]query.FilterValue, len(f.Values)+2)
	for k, v := range f.Values {
		values[k] = v
	}
	var said []string
	for _, d := range pickDims(blk) {
		label := labels[d.name]
		if label == nil {
			continue
		}
		def, v, ok := markFilter(ds, d, *label)
		if !ok {
			return query.Filters{}, "", fmt.Errorf("%w: %q is not a %s of %s", ErrNotAMark, *label, d.name, blk.Heading())
		}
		defs = append(defs, def)
		values[def.Name] = v
		said = append(said, *label)
	}
	if len(said) == 0 {
		return query.Filters{}, "", fmt.Errorf("%w: no label to narrow %s by", ErrNotAMark, blk.Heading())
	}
	return query.Filters{Defs: defs, Values: values}, strings.Join(said, " · "), nil
}

/*
markFilter is a filter over one of a chart's dimensions holding what a label
stands for: a text label as itself, a date's bucket as its first and last day.
Named so no report filter can share its name — it is not one of the report's,
and a report filter by the same name would otherwise be replaced by it.
*/
func markFilter(ds definition.Dataset, d pickDim, label string) (definition.Filter, query.FilterValue, bool) {
	field, ok := ds.Field(d.ref.Field)
	if !ok {
		return definition.Filter{}, query.FilterValue{}, false
	}
	def := definition.Filter{Name: "mark " + d.name, Bind: map[string]string{ds.Name: d.ref.Field}}
	switch {
	case field.Type == "string":
		def.Type = definition.String
		return def, query.FilterValue{Op: query.In, Values: []any{label}}, true
	case field.Type == "date" && datedGrain(d.ref.Grain):
		def.Type = definition.Date
		if label == "" {
			return def, query.FilterValue{}, true
		}
		from, to, ok := bucketSpan(label, grainOrDay(d.ref.Grain))
		if !ok {
			return definition.Filter{}, query.FilterValue{}, false
		}
		return def, query.FilterValue{Op: query.Between,
			Values: []any{from.Format(time.DateOnly), to.Format(time.DateOnly)}}, true
	}
	return definition.Filter{}, query.FilterValue{}, false
}

// bucketSpan reads a date bucket's label — see bucketLabel — back into the
// first and last day it stands for.
func bucketSpan(label, grain string) (time.Time, time.Time, bool) {
	var (
		t   time.Time
		err error
	)
	switch grain {
	case "day":
		if len(label) < 10 {
			return time.Time{}, time.Time{}, false
		}
		t, err = time.Parse(time.DateOnly, label[:10])
	case "month":
		t, err = time.Parse("Jan 2006", label)
	case "year":
		t, err = time.Parse("2006", label)
	case "quarter":
		var q, y int
		if _, err = fmt.Sscanf(label, "Q%d %d", &q, &y); err == nil && (q < 1 || q > 4) {
			err = fmt.Errorf("quarter %d", q)
		}
		t = time.Date(y, time.Month((q-1)*3+1), 1, 0, 0, 0, 0, time.UTC)
	default:
		return time.Time{}, time.Time{}, false
	}
	if err != nil {
		return time.Time{}, time.Time{}, false
	}
	return bucketOf(t, grain)
}

// shown is the dataset's fields a reader is shown: all but the hidden ones,
// which are kept for joins and scopes rather than to be read.
func shown(ds definition.Dataset) []string {
	var out []string
	for _, f := range ds.Fields {
		if !f.Hidden {
			out = append(out, f.Name)
		}
	}
	return out
}

// largestFirst orders a mark's rows by the measure its chart draws, largest
// first: the rows that made the bar tall are the ones a reader came for.
func largestFirst(blk definition.Block, ds definition.Dataset) []definition.SortKey {
	if _, ok := ds.Field(blk.Y.Field); !ok || blk.Y.Field == "" {
		return nil
	}
	return []definition.SortKey{{Field: blk.Y.Field, Dir: "desc"}}
}
