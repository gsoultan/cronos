// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for threshold.go: what a schedule's `when` accepts and when it fires.

package definition_test

import (
	"strings"
	"testing"

	"github.com/gsoultan/cronos/internal/core/definition"
)

func line(v float64) *float64 { return &v }

// A `when` must name a stat and draw a line it can cross, and a band drawn
// inside out, which every number is outside of, is refused.
func TestAWhenNamesAStatAndALine(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		what string
		when *definition.Threshold
		ok   bool
	}{
		{"no when at all", nil, true},
		{"below a line", &definition.Threshold{Stat: "Revenue", Below: line(500)}, true},
		{"inside a band", &definition.Threshold{Stat: "Revenue", Below: line(10), Above: line(90)}, true},
		{"no stat", &definition.Threshold{Below: line(500)}, false},
		{"no line", &definition.Threshold{Stat: "Revenue"}, false},
		{"a band inside out", &definition.Threshold{Stat: "Revenue", Below: line(90), Above: line(10)}, false},
	} {
		t.Run(c.what, func(t *testing.T) {
			t.Parallel()
			s := schedule("UTC")
			s.When = c.when
			if err := s.Validate(); (err == nil) != c.ok {
				t.Fatalf("Validate() = %v, want ok=%v", err, c.ok)
			}
		})
	}
}

// A burst decides per recipient, so a `when` beside one is refused rather
// than read for nobody in particular.
func TestAWhenCannotSitBesideABurst(t *testing.T) {
	t.Parallel()
	s := schedule("UTC")
	s.When = &definition.Threshold{Stat: "Revenue", Above: line(1)}
	s.Burst = &definition.BurstSpec{Over: definition.OverSpec{Dataset: "customers"}}
	s.Burst.Bind = map[string]string{"customer_id": "{{ .row.id }}"}
	err := s.Validate()
	if err == nil || !strings.Contains(err.Error(), "when") {
		t.Fatalf("a when beside a burst: Validate() = %v, want it refused for the when", err)
	}
}

// Crossed is strict at the line: a figure exactly on it has not crossed.
func TestCrossedIsStrictAtTheLine(t *testing.T) {
	t.Parallel()
	band := definition.Threshold{Stat: "x", Below: line(10), Above: line(90)}
	for _, c := range []struct {
		v    float64
		side string
		ok   bool
	}{
		{5, "below", true}, {10, "", false}, {50, "", false}, {90, "", false}, {95, "above", true},
	} {
		side, _, ok := band.Crossed(c.v)
		if side != c.side || ok != c.ok {
			t.Errorf("Crossed(%v) = %q %v, want %q %v", c.v, side, ok, c.side, c.ok)
		}
	}
}
