// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for heat.go.

package run

import (
	"slices"
	"testing"

	"github.com/gsoultan/cronos/internal/core/definition"
)

// Each coloured column is classed on its own: the margins, a hundred times
// smaller than the revenues, still run the whole ramp. A blank cell stays
// plain, and a column not asked for gets no colour.
func TestEachColouredColumnRunsItsOwnRamp(t *testing.T) {
	f := func(v float64) *float64 { return &v }
	figures := [][]*float64{
		{nil, f(100), f(0.1)}, {nil, f(400), f(0.4)}, {nil, f(900), nil},
		{nil, f(200), f(0.9)}, {nil, f(700), f(0.2)}, {nil, f(50), f(0.6)},
	}
	cols := make([]Column, 3)
	blk := definition.Block{Columns: []string{"rep", "revenue", "margin"}, Heat: []string{"revenue", "margin"}}
	heatCells(cols, blk, figures)
	if cols[0].Shades != nil {
		t.Errorf("a column not asked for was coloured: %v", cols[0].Shades)
	}
	rev, mar := cols[1].Shades, cols[2].Shades
	if rev[5] != 0 || rev[2] != slices.Max(rev) || slices.Max(rev) < 4 {
		t.Errorf("revenue should run the ramp, lowest to highest: %v", rev)
	}
	if mar[2] != -1 {
		t.Errorf("a blank margin was coloured: %v", mar)
	}
	if mar[0] != 0 || mar[3] != slices.Max(mar) || slices.Max(mar) < 3 {
		t.Errorf("margin should run its own ramp: %v", mar)
	}
}
