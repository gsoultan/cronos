// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Trends: the last period against the one before.

package run

import (
	"context"
	"fmt"
	"time"

	"github.com/gsoultan/cronos/internal/core/definition"
	"github.com/gsoultan/cronos/internal/core/principal"
	"github.com/gsoultan/cronos/internal/core/query"
)

// trendMost is as many periods as a stat's line draws: the latest, the rest
// being more than a tile's width can tell apart.
const trendMost = 60

// trended draws a stat with its trend: the figure as any stat's, then its
// measure per period of the trend's date — the same statement a line chart of
// it would be, over the same scoped rows — and the last period against the
// one before as the change the tile reports.
func (s *Service) trended(ctx context.Context, blk definition.Block, ds definition.Dataset,
	engine Engine, params map[string]any, filters query.Filters, pr principal.Principal) (Block, error) {

	out, err := s.run(ctx, blk, ds, engine, params, filters, pr)
	if err != nil {
		return Block{}, err
	}
	// The periods a reader filtered to, at the grain the definition asked for
	// — and, where that leaves fewer than three, at the next finer one until
	// it does not: a report filtered to one month of a monthly trend is one
	// point, which draws no line and has no change to report, when its days
	// are the shape of the month the reader asked about.
	grain := blk.Trend.Grain
	points, starts, err := s.trendOf(ctx, blk, ds, engine, grain, params, filters, pr)
	if err != nil {
		return Block{}, err
	}
	for finer := finerGrain[grain]; len(points) < trendLeast && finer != ""; finer = finerGrain[finer] {
		// A finer grain the engine cannot bucket by — SQLite has no week — is
		// passed over for the one after it, and the definition's own grain
		// stands where none can.
		if p, at, err := s.trendOf(ctx, blk, ds, engine, finer, params, filters, pr); err == nil {
			points, starts, grain = p, at, finer
		}
	}
	out.Trend = points[max(0, len(points)-trendMost):]
	nf := formatOf(ds, blk.Value.Field)
	out.Delta = deltaOf(out.Trend, blk.Trend.Lower(), nf)
	if within, ok := filteredSpan(filters, ds, blk.Trend.Field); ok {
		// The reader picked the period: the change is that period's figure
		// against the one before it, or the same one a year before.
		out.Delta, err = s.spanDelta(ctx, blk, ds, engine, out.figure, within, params, filters, pr)
		if err != nil {
			return Block{}, err
		}
	} else if comparisonFrom(ctx) == CompareYear {
		// Against the same period a year before, or nothing where that
		// cannot be said: a change against the month before, labelled as
		// if it were last year, is the wrong answer to the question asked.
		out.Delta = nil
		if len(points) > 0 && len(starts) == len(points) {
			last := points[len(points)-1]
			before, label, err := s.yearAgo(ctx, blk, ds, engine, grain, starts[len(starts)-1],
				params, filters, pr)
			if err != nil {
				return Block{}, err
			}
			out.Delta = changeOf(last.Value, before, label, blk.Trend.Lower(), nf)
			if before == nil {
				out.Delta = &Delta{Dir: "none", Label: "Nothing in " + label + " to compare with"}
			}
		}
	}
	return out, nil
}

// trendLeast is the fewest periods a trend is drawn from before its grain
// is made finer: two make a line, and three a shape.
const trendLeast = 3

// finerGrain is the grain one step shorter than each.
var finerGrain = map[string]string{"year": "quarter", "quarter": "month", "month": "week", "week": "day"}

// trendOf is the stat's measure per period of grain — the same statement a
// line chart of it would be, over the same scoped and filtered rows — and when
// each period starts, where the engine said so as a date.
func (s *Service) trendOf(ctx context.Context, blk definition.Block, ds definition.Dataset,
	engine Engine, grain string, params map[string]any, filters query.Filters,
	pr principal.Principal) ([]Bar, []time.Time, error) {

	line := definition.Block{Kind: definition.ChartBlock, Chart: definition.LineChart,
		Dataset: blk.Dataset, Filter: blk.Filter, Title: blk.Heading(),
		X: definition.DimensionRef{Field: blk.Trend.Field, Grain: grain}, Y: blk.Value}
	plan, _, err := engine.Builder.BuildBlock(ds, line, params, filters, pr)
	if err != nil {
		return nil, nil, err
	}
	rows, err := engine.Executor.Execute(ctx, plan)
	if err != nil {
		return nil, nil, fmt.Errorf("%w: block %q: %v", ErrExecute, blk.Heading(), err)
	}
	defer rows.Close()
	return readPeriods(rows, grain)
}

// readPeriods is readSeries, keeping when each bucket starts. A bucket that
// is not a date leaves the starts short, which says no period can be named.
func readPeriods(rows Rows, grain string) ([]Bar, []time.Time, error) {
	out, starts := []Bar{}, []time.Time{}
	for rows.Next() {
		var label, value any
		if err := rows.Scan(&label, &value); err != nil {
			return nil, nil, err
		}
		n, _ := number(value)
		out = append(out, Bar{Label: bucketLabel(label, grain), Value: n, Formatted: compact(n)})
		if t, ok := asTime(label); ok {
			starts = append(starts, t)
		}
	}
	return out, starts, rows.Err()
}

// deltaOf is the last period against the one before: nothing where there is
// no period before, or it was nothing — a change from zero has no share.
func deltaOf(points []Bar, lower bool, nf numberFormat) *Delta {
	if len(points) < 2 {
		return nil
	}
	last, before := points[len(points)-1], points[len(points)-2]
	return changeOf(last.Value, &before.Value, before.Label, lower, nf)
}

// changeOf is now against before, said as the tile says it. Nil where there is
// nothing to compare with or it was nothing.
func changeOf(now float64, before *float64, label string, lower bool, nf numberFormat) *Delta {
	if before == nil {
		return nil
	}
	said, ok := nf.change(now, *before)
	if !ok {
		return nil
	}
	dir := "up"
	if now < *before {
		dir = "down"
	}
	return &Delta{Value: said, Dir: dir, Good: (now >= *before) != lower, Label: "vs " + label}
}
