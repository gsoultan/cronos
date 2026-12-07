// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Trends: the last period against the one before.

package run

import (
	"context"
	"fmt"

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
	points, err := s.trendOf(ctx, blk, ds, engine, blk.Trend.Grain, params, filters, pr)
	if err != nil {
		return Block{}, err
	}
	for grain := finerGrain[blk.Trend.Grain]; len(points) < trendLeast && grain != ""; grain = finerGrain[grain] {
		// A finer grain the engine cannot bucket by — SQLite has no week — is
		// passed over for the one after it, and the definition's own grain
		// stands where none can.
		if finer, err := s.trendOf(ctx, blk, ds, engine, grain, params, filters, pr); err == nil {
			points = finer
		}
	}
	out.Trend = points[max(0, len(points)-trendMost):]
	out.Delta = deltaOf(out.Trend, blk.Trend.Lower(), formatOf(ds, blk.Value.Field))
	return out, nil
}

// trendLeast is the fewest periods a trend is drawn from before its grain
// is made finer: two make a line, and three a shape.
const trendLeast = 3

// finerGrain is the grain one step shorter than each.
var finerGrain = map[string]string{"year": "quarter", "quarter": "month", "month": "week", "week": "day"}

// trendOf is the stat's measure per period of grain — the same statement a
// line chart of it would be, over the same scoped and filtered rows.
func (s *Service) trendOf(ctx context.Context, blk definition.Block, ds definition.Dataset,
	engine Engine, grain string, params map[string]any, filters query.Filters, pr principal.Principal) ([]Bar, error) {

	line := definition.Block{Kind: definition.ChartBlock, Chart: definition.LineChart,
		Dataset: blk.Dataset, Filter: blk.Filter, Title: blk.Heading(),
		X: definition.DimensionRef{Field: blk.Trend.Field, Grain: grain}, Y: blk.Value}
	plan, _, err := engine.Builder.BuildBlock(ds, line, params, filters, pr)
	if err != nil {
		return nil, err
	}
	rows, err := engine.Executor.Execute(ctx, plan)
	if err != nil {
		return nil, fmt.Errorf("%w: block %q: %v", ErrExecute, blk.Heading(), err)
	}
	defer rows.Close()
	return readSeries(rows, grain)
}

// deltaOf is the last period against the one before: nothing where there is
// no period before, or it was nothing — a change from zero has no share.
func deltaOf(points []Bar, lower bool, nf numberFormat) *Delta {
	if len(points) < 2 {
		return nil
	}
	last, before := points[len(points)-1], points[len(points)-2]
	said, ok := nf.change(last.Value, before.Value)
	if !ok {
		return nil
	}
	dir := "up"
	if last.Value < before.Value {
		dir = "down"
	}
	return &Delta{Value: said, Dir: dir,
		Good: (last.Value >= before.Value) != lower, Label: "vs " + before.Label}
}
