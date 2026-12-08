// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for reading quantile groups into spreads.

package run

import (
	"math"
	"testing"
)

// A thousand rows, 1 to 1,000, read as the query groups them: a hundred
// groups of ten. Each quartile is placed inside the group its rank falls
// in by how far into it the rank is — exactly the nearest rank's here,
// because the rows are evenly spread.
func TestAThousandRowsInAHundredGroups(t *testing.T) {
	s := spreadRows{label: "all"}
	for k := range 100 {
		lo := float64(k*10 + 1)
		s.groups = append(s.groups, quantile{rows: 10, lo: lo, hi: lo + 9, mean: lo + 4.5})
	}
	got := s.spread()
	if got.N != 1000 || got.Q1 != 250 || got.Median != 500.5 || got.Q3 != 750 {
		t.Errorf("spread %+v, want 1,000 rows, quartiles 250 and 750, median 500.5", got)
	}
	// Flat rows make a flat curve: no point in the middle half stands more
	// than a tenth off the others.
	a := spanAxis([]float64{1, 1000})
	c := curves([]spreadRows{s}, a)[0]
	lo, hi := math.Inf(1), 0.0
	for k, v := range c {
		at := a.Min + (a.Max-a.Min)*float64(k)/float64(len(c)-1)
		if at > 250 && at < 750 {
			lo, hi = math.Min(lo, v), math.Max(hi, v)
		}
	}
	if hi != 1 || lo < 0.9 {
		t.Errorf("the middle of a flat spread runs %v to %v, want it level at one", lo, hi)
	}
}

// Every row at one value has no spread to smooth by: a spike, not a
// division by nothing.
func TestOneValueIsASpike(t *testing.T) {
	s := spreadRows{groups: []quantile{{rows: 5, lo: 40, hi: 40, mean: 40}}}
	c := curves([]spreadRows{s}, spanAxis([]float64{40}))[0]
	for _, v := range c {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			t.Fatalf("curve %v", c)
		}
	}
	if s.spread().Median != 40 {
		t.Errorf("median %v", s.spread().Median)
	}
}
