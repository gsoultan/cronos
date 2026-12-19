// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for printsmooth.go.

package run

import "testing"

// A smoothed line passes through every point and, between two, stays between
// their values: a curve that overshoots draws a peak no row has.
func TestACurveNeverOvershootsItsPoints(t *testing.T) {
	pts := [][2]float64{{0, 0.9}, {1, 0.1}, {2, 0.1}, {3, 0.8}, {4, 0.75}, {5, 0.2}}
	out := curved(pts)
	if len(out) != (len(pts)-1)*smoothSamples+1 {
		t.Fatalf("want %d samples, got %d", (len(pts)-1)*smoothSamples+1, len(out))
	}
	for i := 0; i < len(pts)-1; i++ {
		lo, hi := min(pts[i][1], pts[i+1][1]), max(pts[i][1], pts[i+1][1])
		for _, p := range out[i*smoothSamples : (i+1)*smoothSamples+1] {
			if p[1] < lo-1e-9 || p[1] > hi+1e-9 {
				t.Errorf("between %v and %v the curve reaches %v", pts[i], pts[i+1], p)
			}
		}
		if out[i*smoothSamples] != pts[i] {
			t.Errorf("the curve misses point %d: %v", i, out[i*smoothSamples])
		}
	}
	if out[len(out)-1] != pts[len(pts)-1] {
		t.Error("the curve misses the last point")
	}
	if got := curved(pts[:2]); len(got) != 2 {
		t.Errorf("two points are a straight line, got %d", len(got))
	}
}
