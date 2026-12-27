// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// A filtered period against the one before it.

package run

import (
	"context"
	"time"

	"github.com/gsoultan/cronos/internal/core/definition"
	"github.com/gsoultan/cronos/internal/core/principal"
	"github.com/gsoultan/cronos/internal/core/query"
)

// period is the dates a reader filtered a stat's trend to, both days in it.
type period struct{ from, to time.Time }

// filteredSpan is the range the reader's filters put on field in ds, where
// they put one: a date filter bound to that field, between two days.
func filteredSpan(f query.Filters, ds definition.Dataset, field string) (period, bool) {
	for _, def := range f.Defs {
		if bound, ok := def.Binds(ds.Name); !ok || bound != field {
			continue
		}
		v, ok := f.Values[def.Name]
		if !ok || v.Op != query.Between || len(v.Values) != 2 {
			continue
		}
		from, okFrom := asTime(v.Values[0])
		to, okTo := asTime(v.Values[1])
		if okFrom && okTo && !to.Before(from) {
			return period{from, to}, true
		}
	}
	return period{}, false
}

// months is how many whole calendar months the span is, or 0 where it does
// not start on a first and end on a last.
func (s period) months() int {
	end := s.to.AddDate(0, 0, 1)
	if s.from.Day() != 1 || end.Day() != 1 {
		return 0
	}
	return (end.Year()-s.from.Year())*12 + int(end.Month()-s.from.Month())
}

// before is the span a comparison reads against. The one just before, as
// long: September for October, the third quarter for the fourth, the
// fourteen days before a fortnight. Or the same span a year earlier — whole
// months by the calendar, and days 52 weeks back, so a Monday is compared
// with a Monday.
func (s period) before(c Comparison) period {
	n := s.months()
	switch {
	case c == CompareYear && n > 0:
		return period{s.from.AddDate(-1, 0, 0), s.to.AddDate(0, 0, 1).AddDate(-1, 0, -1)}
	case c == CompareYear:
		return period{s.from.AddDate(0, 0, -364), s.to.AddDate(0, 0, -364)}
	case n > 0:
		return period{s.from.AddDate(0, -n, 0), s.from.AddDate(0, 0, -1)}
	default:
		days := int(s.to.Sub(s.from).Hours()/24) + 1
		return period{s.from.AddDate(0, 0, -days), s.from.AddDate(0, 0, -1)}
	}
}

// label is the span as a reader names it: 2025, Sep 2026, Jul – Sep 2026,
// 30 Sep 2026, 17 – 30 Sep 2026.
func (s period) label() string {
	n := s.months()
	sameYear := s.from.Year() == s.to.Year()
	switch {
	case n == 12 && s.from.Month() == time.January:
		return s.from.Format("2006")
	case n == 1:
		return s.from.Format("Jan 2006")
	case n > 0 && sameYear:
		return s.from.Format("Jan") + " – " + s.to.Format("Jan 2006")
	case n > 0:
		return s.from.Format("Jan 2006") + " – " + s.to.Format("Jan 2006")
	case s.from.Equal(s.to):
		return s.from.Format("2 Jan 2006")
	case sameYear && s.from.Month() == s.to.Month():
		return s.from.Format("2") + " – " + s.to.Format("2 Jan 2006")
	case sameYear:
		return s.from.Format("2 Jan") + " – " + s.to.Format("2 Jan 2006")
	default:
		return s.from.Format("2 Jan 2006") + " – " + s.to.Format("2 Jan 2006")
	}
}

// spanDelta is a stat's figure over the reader's filtered span against the
// same figure over the span the comparison names: the whole of October
// against the whole of September, rather than its last day against the day
// before, which is what the trend's last two points are once a month is read
// by day — and a noisy answer to a question nobody asked.
//
// The figure is the stat's own statement run again, so an average is the
// period's average and a distinct count its own, which adding the trend's
// points up would get wrong.
func (s *Service) spanDelta(ctx context.Context, blk definition.Block, ds definition.Dataset,
	engine Engine, now *float64, within period, params map[string]any, filters query.Filters,
	pr principal.Principal) (*Delta, error) {

	prior := within.before(comparisonFrom(ctx))
	label := prior.label()
	was, err := s.run(ctx, blk, ds, engine, params,
		yearFilters(filters, ds, blk.Trend.Field, prior.from, prior.to.AddDate(0, 0, 1)), pr)
	if err != nil {
		return nil, err
	}
	if now == nil {
		return nil, nil
	}
	if d := changeOf(*now, was.figure, label, blk.Trend.Lower(), formatOf(ds, blk.Value.Field)); d != nil {
		return d, nil
	}
	return &Delta{Dir: "none", Label: "Nothing in " + label + " to compare with"}, nil
}
