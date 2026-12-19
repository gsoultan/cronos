// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// The same period a year before, for a stat compared against last year.

package run

import (
	"context"
	"time"

	"github.com/gsoultan/cronos/internal/core/definition"
	"github.com/gsoultan/cronos/internal/core/principal"
	"github.com/gsoultan/cronos/internal/core/query"
)

// yearAgo is the stat's measure over the period a year before the one that
// starts at at, and that period's name. Nil where it held no rows.
//
// Read through the same builder as every other block, so the reader's row
// scope applies to last year exactly as to this one. What is set aside is
// only the reader's own filter on the trend's date: a reader looking at 2026
// has filtered out the October 2025 they asked to be compared with.
func (s *Service) yearAgo(ctx context.Context, blk definition.Block, ds definition.Dataset,
	engine Engine, grain string, at time.Time, params map[string]any, filters query.Filters,
	pr principal.Principal) (*float64, string, error) {

	from, to := priorSpan(at, grain)
	label := bucketLabel(from, grain)
	if grain == "day" || grain == "week" {
		// A day's label leaves out its year, which is the one thing a
		// comparison with last year has to say.
		label = from.Format("2 Jan 2006")
	}
	points, _, err := s.trendOf(ctx, blk, ds, engine, grain, params,
		yearFilters(filters, ds, blk.Trend.Field, from, to), pr)
	if err != nil || len(points) != 1 {
		return nil, label, err
	}
	return &points[0].Value, label, nil
}

// priorSpan is the period a year before the one starting at at, as the first
// instant in it and the first after it. A day or a week goes back 52 weeks
// rather than a calendar year, so a Monday is compared with a Monday: a
// weekday against a weekend is a change in the calendar, not in the business.
func priorSpan(at time.Time, grain string) (time.Time, time.Time) {
	switch grain {
	case "day":
		from := at.AddDate(0, 0, -364)
		return from, from.AddDate(0, 0, 1)
	case "week":
		from := at.AddDate(0, 0, -364)
		return from, from.AddDate(0, 0, 7)
	case "quarter":
		from := at.AddDate(-1, 0, 0)
		return from, from.AddDate(0, 3, 0)
	case "year":
		from := at.AddDate(-1, 0, 0)
		return from, from.AddDate(1, 0, 0)
	default:
		from := at.AddDate(-1, 0, 0)
		return from, from.AddDate(0, 1, 0)
	}
}

// yearFilters is filters with the reader's filters on field in ds set aside
// and the prior period put in their place, as two filters the report does not
// declare: from, inclusive, and to, exclusive.
func yearFilters(f query.Filters, ds definition.Dataset, field string, from, to time.Time) query.Filters {
	// Not identifiers, so no filter an author declares can share a name.
	const lower, upper = "~compare-from", "~compare-to"
	bind := map[string]string{ds.Name: field}
	out := query.Filters{
		Defs: []definition.Filter{
			{Name: lower, Type: definition.Date, Bind: bind},
			{Name: upper, Type: definition.Date, Bind: bind},
		},
		Values: map[string]query.FilterValue{
			lower: {Op: query.Gte, Values: []any{from.Format(time.DateOnly)}},
			upper: {Op: query.Lt, Values: []any{to.Format(time.DateOnly)}},
		},
	}
	for _, def := range f.Defs {
		if bound, ok := def.Binds(ds.Name); ok && bound == field {
			continue
		}
		out.Defs = append(out.Defs, def)
		if v, ok := f.Values[def.Name]; ok {
			out.Values[def.Name] = v
		}
	}
	return out
}
