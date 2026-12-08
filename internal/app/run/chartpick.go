// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// ChartPick is a report filter a click on a chart sets: the one bound, in the
// chart's dataset, to the field the chart groups by.

package run

import (
	"time"

	"github.com/gsoultan/cronos/internal/core/definition"
	"github.com/gsoultan/cronos/internal/core/query"
)

/*
ChartPick is a report filter a click on a chart sets: the one bound, in the
chart's dataset, to the field the chart groups by. Clicking a bar, a slice or a
point narrows every block the filter reaches to what was clicked — the table
under the chart, the totals over it — and clicking it again lets go.

On says which of the chart's dimensions the filter is bound to: "x", the
categories, or "series", what a stack, a ring or a flow splits them by. A chart
can carry one of each.

A text field's label is the value the filter takes as it is. A date's is a
bucket — "Mar 2026", "Q1 2026", "2026" — and Grain says which, so a viewer can
send the bucket as the `between` of its first and last day. Day and week labels
carry no year and are not offered: a label that cannot be turned back into the
dates it stands for is not a value of anything.

Values are what the filter holds now — the labels picked, or a date's two
ends — so a viewer can tell a click that picks from one that lets go, and mark
what is picked.
*/
type ChartPick struct {
	Filter string   `json:"filter"`
	On     string   `json:"on"`
	Grain  string   `json:"grain,omitempty"`
	Values []string `json:"values,omitempty"`
}

// pickable reports whether a chart type draws marks a reader can click to
// mean one category: everything that buckets a dimension, less the charts
// whose marks are not categories — a waterfall's steps end in a total, a
// funnel's stages are measures, a gauge is one number.
func pickable(c definition.ChartType) bool {
	switch c {
	case definition.WaterfallChart, definition.FunnelChart, definition.GaugeChart,
		definition.HistogramChart, definition.DotplotChart, definition.MapChart, "":
		return false
	}
	return true
}

// chartPicks are the filters a click on this chart can set, and what they
// hold now.
func chartPicks(r definition.Report, blk definition.Block, ds definition.Dataset,
	values map[string]query.FilterValue) []ChartPick {

	var out []ChartPick
	for _, on := range pickDims(blk) {
		f, grain, ok := dimFilter(r, ds, on.ref)
		if !ok {
			continue
		}
		p := ChartPick{Filter: f.Name, On: on.name, Grain: grain}
		if grain == "" {
			p.Values = texts(values[f.Name])
		} else {
			p.Values = dateEnds(values[f.Name])
		}
		out = append(out, p)
	}
	return out
}

type pickDim struct {
	name string
	ref  definition.DimensionRef
}

// pickDims are the dimensions of a chart a click can mean.
func pickDims(blk definition.Block) []pickDim {
	if blk.Kind != definition.ChartBlock || !pickable(blk.Chart) {
		return nil
	}
	var out []pickDim
	if blk.X.Field != "" {
		out = append(out, pickDim{"x", blk.X})
	}
	if blk.Series.Field != "" {
		out = append(out, pickDim{"series", blk.Series})
	}
	return out
}

/*
dimFilter is the report filter bound, in ds, to the field a dimension groups
by, if there is one — and, for a date, the grain its labels are buckets of.

Text takes a string or an enum filter: the label is the value. A date takes a
date filter, and only at a grain whose labels say the year; a calendar's days,
which have no grain, are ISO dates and say it too.
*/
func dimFilter(r definition.Report, ds definition.Dataset, ref definition.DimensionRef) (definition.Filter, string, bool) {
	field, _ := ds.Field(ref.Field)
	for _, f := range r.Filters {
		bound, ok := f.Binds(ds.Name)
		if !ok || bound != ref.Field {
			continue
		}
		switch {
		case field.Type == "string" && (f.Type == definition.String || f.Type == definition.Enum):
			return f, "", true
		case field.Type == "date" && f.Type == definition.Date && datedGrain(ref.Grain):
			return f, grainOrDay(ref.Grain), true
		}
	}
	return definition.Filter{}, "", false
}

// datedGrain reports whether a date bucketed at g is labelled with its year.
func datedGrain(g string) bool {
	return g == "" || g == "month" || g == "quarter" || g == "year"
}

func grainOrDay(g string) string {
	if g == "" {
		return "day"
	}
	return g
}

// dateEnds is a date filter's two ends, when it holds a `between`.
func dateEnds(v query.FilterValue) []string {
	if v.Op != query.Between || len(v.Values) != 2 {
		return nil
	}
	out := make([]string, 0, 2)
	for _, x := range v.Values {
		s, ok := x.(string)
		if !ok {
			return nil
		}
		out = append(out, s)
	}
	return out
}

/*
isBucket reports whether a date filter's value is exactly one bucket at grain:
from its first day to its last. That is what a click on a chart sends, and the
only date value a chart is the control for — a range typed in the filter bar
narrows the chart like everything else, or a reader who asks for the first
quarter would still be shown twelve months.
*/
func isBucket(v query.FilterValue, grain string) bool {
	ends := dateEnds(v)
	if ends == nil {
		return false
	}
	from, err := time.Parse(time.DateOnly, ends[0])
	if err != nil {
		return false
	}
	to, err := time.Parse(time.DateOnly, ends[1])
	if err != nil {
		return false
	}
	start, end, ok := bucketOf(from, grain)
	return ok && start.Equal(from) && end.Equal(to)
}

// bucketOf is the first and last day of the bucket at grain that t falls in.
func bucketOf(t time.Time, grain string) (time.Time, time.Time, bool) {
	y, m, d := t.Date()
	switch grain {
	case "day":
		day := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
		return day, day, true
	case "month":
		first := time.Date(y, m, 1, 0, 0, 0, 0, time.UTC)
		return first, first.AddDate(0, 1, -1), true
	case "quarter":
		first := time.Date(y, (m-1)/3*3+1, 1, 0, 0, 0, 0, time.UTC)
		return first, first.AddDate(0, 3, -1), true
	case "year":
		first := time.Date(y, 1, 1, 0, 0, 0, 0, time.UTC)
		return first, first.AddDate(1, 0, -1), true
	}
	return time.Time{}, time.Time{}, false
}
