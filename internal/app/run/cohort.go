// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// A cohort chart's triangle: each cohort's measure by period, as a share of its first.

package run

import (
	"slices"
	"strconv"

	"github.com/gsoultan/cronos/internal/core/definition"
)

// readCohort reads a cohort chart as a grid with a row per cohort of x and a
// column per period of series, then writes each cell as its share of the
// cohort's first period: of the customers who joined in March, how many were
// still buying three months in.
//
// The first column says how large each cohort is, in the measure's own
// terms, because a share of twelve customers and a share of twelve hundred
// are different findings. It is shaded as the whole it is. The others are
// shaded by share on one scale for the whole grid, equal steps from nothing
// to all of them, so a darker cell is a cohort that kept more, whichever
// cohort it is. A period no row reached — the months a recent cohort has not
// lived yet — is left empty, which is what draws the triangle.
func (out *Block) readCohort(blk definition.Block, rows Rows) error {
	g, err := readHeatmap(blk, rows)
	if err != nil {
		return err
	}
	// The grid reads x across; a cohort reads it down.
	cohorts, periods := g.columns, g.rows
	sortNumeric(periods)
	at := map[[2]string]Cell{}
	for _, c := range g.cells {
		at[[2]string{c.Column, c.Row}] = c
	}
	out.HeatRows, out.HeatColumns = cohorts, periods
	out.Cells = make([]Cell, 0, len(cohorts)*len(periods))
	for _, cohort := range cohorts {
		var base float64
		if len(periods) > 0 {
			base = at[[2]string{cohort, periods[0]}].Value
		}
		for j, p := range periods {
			c := at[[2]string{cohort, p}]
			cell := Cell{Row: cohort, Column: p, Value: c.Value, Empty: c.Empty || c.Row == ""}
			switch {
			case cell.Empty:
			case j == 0:
				cell.Formatted, cell.Step = compact(c.Value), RampSteps-1
			case base != 0:
				cell.Value = c.Value / base
				cell.Formatted, cell.Step = percentOf(cell.Value), shareStep(cell.Value)
			default:
				cell.Empty = true
			}
			out.Cells = append(out.Cells, cell)
		}
	}
	if g.full > len(g.cells) {
		out.Total = g.full
	}
	return nil
}

// shareStep is the ramp's shade for a share: equal steps from nothing to the
// whole, so the shades mean the same share in every cohort and every report.
func shareStep(share float64) int {
	s := int(share * RampSteps)
	return max(0, min(s, RampSteps-1))
}

// sortNumeric puts labels in their numbers' order when every one is a number
// — months in, 0 to 11, which a query may return as 0, 1, 10, 11, 2 — and
// leaves them as they came otherwise.
func sortNumeric(labels []string) {
	nums := make(map[string]float64, len(labels))
	for _, l := range labels {
		v, err := strconv.ParseFloat(l, 64)
		if err != nil {
			return
		}
		nums[l] = v
	}
	slices.SortStableFunc(labels, func(a, b string) int {
		switch {
		case nums[a] < nums[b]:
			return -1
		case nums[a] > nums[b]:
			return 1
		}
		return 0
	})
}

// writeCohort writes each cohort's size in the measure's format; the shares
// after it are already percentages.
func (b *Block) writeCohort(nf numberFormat) {
	if nf.plain() || len(b.HeatColumns) == 0 {
		return
	}
	for i := range b.Cells {
		if c := &b.Cells[i]; !c.Empty && c.Column == b.HeatColumns[0] {
			c.Formatted = nf.short(c.Value)
		}
	}
}
