// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Reads a chart's quantile groups into a spread per category, and the scale
// the number is read along.

package run

import (
	"math"

	"github.com/gsoultan/cronos/internal/core/definition"
	"github.com/gsoultan/cronos/internal/core/query"
)

// quantile is one ranked group of a category's rows: how many, the least and
// greatest value among them, and their mean.
type quantile struct {
	rows         int
	lo, hi, mean float64
}

// spreadRows is a category's groups as read, before any shape is drawn.
type spreadRows struct {
	label  string
	groups []quantile
}

// readSpreads reads a chart's quantile groups, a category at a time, into a
// spread each with its quartiles, and the scale over every value read. The
// rows come ordered by category and then rank, so a category ends where the
// next label starts; past query.MaxSpreads categories the rest are dropped,
// which the query's own limit already cut part-way through.
func readSpreads(blk definition.Block, rows Rows) ([]spreadRows, Axis, error) {
	var out []spreadRows
	var reach []float64
	last := ""
	for rows.Next() {
		var label any
		f := make([]any, 5) // k, rows, lo, hi, mean
		dest := []any{}
		if blk.X.Field != "" {
			dest = append(dest, &label)
		}
		for i := range f {
			dest = append(dest, &f[i])
		}
		if err := rows.Scan(dest...); err != nil {
			return nil, Axis{}, err
		}
		name := ""
		if blk.X.Field != "" {
			name = bucketLabel(label, blk.X.Grain)
		}
		if len(out) == 0 || name != last {
			if len(out) == query.MaxSpreads {
				break
			}
			out = append(out, spreadRows{label: name})
			last = name
		}
		q := quantileOf(f)
		g := &out[len(out)-1]
		g.groups = append(g.groups, q)
		reach = append(reach, q.lo, q.hi)
	}
	return out, spanAxis(reach), rows.Err()
}

func quantileOf(f []any) quantile {
	num := func(i int) float64 {
		v, _ := number(f[i])
		return v
	}
	return quantile{rows: int(num(1)), lo: num(2), hi: num(3), mean: num(4)}
}

// spread is the category's count, quartiles and median, formatted plainly.
func (s spreadRows) spread() Spread {
	n := 0
	for _, g := range s.groups {
		n += g.rows
	}
	out := Spread{Label: s.label, N: n, Q1: s.atShare(n, 0.25), Q3: s.atShare(n, 0.75)}
	// The median is the mean of the two middle ranks, as a box plot's is:
	// the same rank twice when the count is odd.
	out.Median = (s.atRank((n+1)/2) + s.atRank(n/2+1)) / 2
	out.Said = [3]string{compact(out.Q1), compact(out.Median), compact(out.Q3)}
	return out
}

// atShare is the nearest-rank value a share of the way up n rows.
func (s spreadRows) atShare(n int, share float64) float64 {
	return s.atRank(max(1, int(math.Ceil(share*float64(n)))))
}

// atRank is the value of the rank'th row, counted from 1: placed between the
// least and greatest of the group it falls in by how far into the group it
// is, which is exactly it where a group is one row, or its first or last.
func (s spreadRows) atRank(rank int) float64 {
	seen := 0
	for _, g := range s.groups {
		if seen+g.rows >= rank {
			if g.rows < 2 {
				return g.hi
			}
			return g.lo + (g.hi-g.lo)*float64(rank-seen-1)/float64(g.rows-1)
		}
		seen += g.rows
	}
	if len(s.groups) == 0 {
		return 0
	}
	return s.groups[len(s.groups)-1].hi
}

// readQuantiles reads a chart drawn from quantiles into its spreads and the
// scale its number is read along, with the shape its type draws.
func (out *Block) readQuantiles(blk definition.Block, rows Rows) error {
	groups, a, err := readSpreads(blk, rows)
	if err != nil {
		return err
	}
	out.Spreads = make([]Spread, len(groups))
	for i, g := range groups {
		out.Spreads[i] = g.spread()
	}
	switch blk.Chart {
	case definition.BeeswarmChart:
		for i, g := range groups {
			out.Spreads[i].Dots = g.dots()
		}
	case definition.EcdfChart:
		for i, g := range groups {
			out.Spreads[i].Rises = g.rises()
		}
		share := shareAxis(nil)
		out.YAxis = &share
	default:
		shapes := curves(groups, a)
		for i := range out.Spreads {
			out.Spreads[i].Curve = shapes[i]
		}
	}
	if blk.Chart.Upright() {
		out.YAxis = &a
	} else {
		out.XAxis = &a
	}
	return nil
}

// dots are the category's groups as a beeswarm draws them, each at its mean.
func (s spreadRows) dots() []Dot {
	out := make([]Dot, len(s.groups))
	for i, g := range s.groups {
		out[i] = Dot{At: g.mean, Rows: g.rows}
	}
	return out
}
