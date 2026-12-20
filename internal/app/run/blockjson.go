// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// JSON encoding of a block, emitting only the fields its kind owns.

package run

import "encoding/json"

// MarshalJSON emits only the fields the block's kind owns, and always emits
// those.
//
// Neither of the obvious spellings works. Plain tags put `"series": null` on
// every stat tile — noise a client has to know to ignore. `omitempty` drops an
// *empty* collection too, so a chart that matched no rows loses the key
// entirely and a client reading `series.map` crashes on the emptiest, most
// ordinary case there is.
//
// A client should never have to distinguish absent from empty, so for the kind
// that owns a collection it is always there, and for the kinds that do not it
// never is.
func (b Block) MarshalJSON() ([]byte, error) {
	out := map[string]any{"kind": b.Kind, "title": b.Title}
	if b.Coverage != nil {
		out["coverage"] = b.Coverage
	}

	switch b.Kind {
	case "stat", "text":
		out["value"] = b.Value
		if b.Trend != nil {
			out["trend"] = b.Trend
		}
		if b.Delta != nil {
			out["delta"] = b.Delta
		}
		if b.Goal != nil {
			out["goal"] = b.Goal
		}
		if b.Kind == "text" {
			out["style"] = b.Style
		}
	case "chart":
		out["chart"] = b.Chart
		out["series"] = nonNilBars(b.Series)
		if b.Width != "" {
			out["width"] = b.Width
		}
		b.chartJSON(out)
		if len(b.Picks) > 0 {
			out["picks"] = b.Picks
		}
		if b.Drill != nil {
			out["drill"] = b.Drill
		}
	case "table":
		out["columns"] = nonNilColumns(b.Columns)
		out["rows"] = nonNilRows(b.Rows)
		out["total"] = b.Total
	}
	return json.Marshal(out)
}

func nonNilBars(v []Bar) []Bar {
	if v == nil {
		return []Bar{}
	}
	return v
}

func nonNilColumns(v []Column) []Column {
	if v == nil {
		return []Column{}
	}
	return v
}

func nonNilRows(v [][]string) [][]string {
	if v == nil {
		return [][]string{}
	}
	return v
}

// chartJSON adds the keys the chart's own type owns.
//
// The same rule as the switch above, one level down: a chart type that carries
// a collection always emits it, and one that does not never does. `series` is
// emitted for every chart regardless, because it is the chart *kind's*
// collection and a viewer reading `series.map` predates knowing there was a
// type to ask about.
func (b Block) chartJSON(out map[string]any) {
	if !b.measuredJSON(out) {
		b.shapeJSON(out)
	}

	// The vertical scale cuts across the shapes above rather than belonging to
	// one of them: a line carries groups or a series, a scatter carries
	// points, and both are read against a measured axis. A bar has none, which
	// is why this asks whether there is one rather than which shape it is.
	if b.YAxis != nil {
		out["yAxis"] = b.YAxis
	}
	if b.Facets {
		out["facets"] = true
	}
	// Lines across that scale, which only a chart that drew some carries.
	if len(b.References) > 0 {
		out["references"] = b.References
	}
	// A control chart's band, and the points beyond it — none is a finding,
	// so it is sent empty rather than left out.
	if b.Limits != nil {
		out["limits"], out["outside"] = b.Limits, b.Outside
	}
	if b.Step {
		out["step"] = true
	}
	if b.Smooth {
		out["smooth"] = true
	}
	if b.Forecast != nil {
		out["forecast"] = b.Forecast
	}
}

// measuredJSON adds the shapes read along a measured scale of their own — a
// scatter's points, a bullet chart's rows, a histogram's bins — with that
// scale, and reports whether the block was one.
func (b Block) measuredJSON(out map[string]any) bool {
	switch {
	case b.Points != nil:
		out["points"] = b.Points
		if b.Quadrants != nil {
			out["quadrants"] = b.Quadrants
		}
	case b.Bullets != nil:
		out["bullets"], out["bands"] = b.Bullets, b.Bands
	case b.Bins != nil:
		out["bins"] = b.Bins
		if b.PerDot > 0 {
			out["perDot"] = b.PerDot
		}
	case b.Dumbbells != nil:
		out["dumbbells"], out["ends"] = b.Dumbbells, b.Ends
	case b.Variances != nil:
		out["variances"], out["ends"] = b.Variances, b.Ends
	case b.Divergences != nil:
		out["divergences"], out["levels"] = b.Divergences, b.Levels
	case b.Spans != nil:
		out["spans"] = b.Spans
		if b.Today != nil {
			out["today"] = b.Today
		}
	default:
		return false
	}
	out["xAxis"] = b.XAxis
	return true
}

// shapeJSON adds every other chart's own collection.
func (b Block) shapeJSON(out map[string]any) {
	switch {
	case b.Map != nil:
		out["map"] = b.Map
	case b.Groups != nil:
		out["groups"] = b.Groups
		out["stacked"] = b.Stacked
		// Each stack's height, or a sunburst's whole.
		if b.Totals != nil {
			out["totals"] = b.Totals
		}
		if b.Percent {
			out["percent"] = true
		}
	case b.Gauge != nil:
		out["gauge"] = b.Gauge
	case b.Boxes != nil:
		out["boxes"] = b.Boxes
	case b.Spreads != nil:
		out["spreads"] = b.Spreads
		if b.XAxis != nil {
			out["xAxis"] = b.XAxis
		}
	case b.Sankey != nil:
		out["sankey"] = b.Sankey
	case b.Days != nil:
		out["days"] = b.Days
	case b.Tracks != nil:
		out["tracks"] = b.Tracks
		if b.Axis2 != nil {
			out["axis2"] = b.Axis2
		}
	case b.Stages != nil:
		out["stages"] = b.Stages
	case b.Steps != nil:
		out["steps"] = b.Steps
	case b.Cells != nil:
		out["cells"] = b.Cells
		out["heatRows"] = b.HeatRows
		out["heatColumns"] = b.HeatColumns
	case b.Candles != nil:
		out["candles"] = b.Candles
	case b.Tree != nil:
		out["tree"] = b.Tree
	case b.Squares != nil:
		out["squares"] = b.Squares
	case b.Segments != nil:
		out["segments"] = b.Segments
	case b.Rects != nil:
		out["rects"] = b.Rects
	case b.Totals != nil:
		// A share chart's whole, for the middle of a donut.
		out["totals"] = b.Totals
	}
}
