// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for naming the periods a forecast runs through, and for steps.

package run

import (
	"slices"
	"testing"
)

func TestTheBucketsAheadAreNamedAsTheDatabaseWould(t *testing.T) {
	for _, c := range []struct {
		last, grain string
		want        []string
	}{
		{"Nov 2026", "month", []string{"Dec 2026", "Jan 2027", "Feb 2027"}},
		{"Q3 2026", "quarter", []string{"Q4 2026", "Q1 2027", "Q2 2027"}},
		{"2026", "year", []string{"2027", "2028", "2029"}},
		// A label that is not a bucket of the grain names nothing, rather
		// than guessing.
		{"Retail", "month", nil},
		{"w/c 2 Jan", "week", nil},
	} {
		if got := nextBuckets(c.last, c.grain, 3); !slices.Equal(got, c.want) {
			t.Errorf("after %q by %s: %q, want %q", c.last, c.grain, got, c.want)
		}
	}
}

func TestAStepHoldsEachValueToTheNextPoint(t *testing.T) {
	got := stepped([][2]float64{{0.1, 0.9}, {0.5, 0.4}, {0.9, 0.6}})
	want := [][2]float64{{0.1, 0.9}, {0.5, 0.9}, {0.5, 0.4}, {0.9, 0.4}, {0.9, 0.6}}
	if !slices.Equal(got, want) {
		t.Errorf("steps %v, want %v", got, want)
	}
}
