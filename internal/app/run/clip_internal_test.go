// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for clipRing: plain land cut to a printed map's box.

package run

import "testing"

func TestARingIsCutToTheBox(t *testing.T) {
	box := Bounds{MinX: 0, MinY: 0, MaxX: 1, MaxY: 1}
	// A square twice the box's size, centred on its corner.
	cut := clipRing([][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}}, box)
	for _, p := range cut {
		if p[0] < 0 || p[0] > 1 || p[1] < 0 || p[1] > 1 {
			t.Fatalf("%v is outside the box: %v", p, cut)
		}
	}
	if len(cut) != 4 {
		t.Errorf("want the box's own corners, got %v", cut)
	}
	if got := clipRing([][2]float64{{2, 2}, {3, 2}, {3, 3}}, box); got != nil {
		t.Errorf("a ring wholly outside survived: %v", got)
	}
}
