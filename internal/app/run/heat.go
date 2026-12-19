// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// heatCells colours the cells of the columns a table asked to, each by where
// its figure falls in its column.

package run

import (
	"slices"

	"github.com/gsoultan/cronos/internal/core/definition"
)

// heatCells colours the cells of the columns a table asked to: each a step
// of the heatmap's ramp, classed by quantile among the figures of its own
// column, as a shaded pivot classes its cells. A cell that is not a number
// stays plain.
//
// Each column on its own classes, because a table's columns are different
// measures — revenue and a margin in percent share no scale. And among the
// rows sent, as data bars are: a table cut at its page size colours the page.
func heatCells(cols []Column, blk definition.Block, figures [][]*float64) {
	for i := range cols {
		if i >= len(blk.Columns) || !slices.Contains(blk.Heat, blk.Columns[i]) {
			continue
		}
		var values []float64
		for _, row := range figures {
			if row[i] != nil {
				values = append(values, *row[i])
			}
		}
		breaks := steps(values)
		shades := make([]int, len(figures))
		for r, row := range figures {
			shades[r] = -1
			if row[i] != nil {
				shades[r] = stepOf(*row[i], breaks)
			}
		}
		cols[i].Shades = shades
	}
}
