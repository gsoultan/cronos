// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Threshold is the figure a schedule waits on before it sends anything.

package definition

import "fmt"

// Threshold turns a schedule into an alert: it runs on its cron as ever, reads
// one stat from its report, and sends only when that figure is past a line.
//
//	when: {stat: Revenue, below: 500000}
//
// Stat names a stat block of the report by its label, the words a reader sees
// above the number, because that is how an author knows it. Below and Above may both be set, for a figure that should stay inside a
// band; the schedule sends when either is crossed. The figure is the stat's
// own, under the schedule's params and its owner's row scope, so an alert
// never reads more than the person who owns it could.
type Threshold struct {
	Stat  string   `json:"stat" yaml:"stat"`
	Below *float64 `json:"below,omitempty" yaml:"below,omitempty"`
	Above *float64 `json:"above,omitempty" yaml:"above,omitempty"`
}

// Crossed says whether v is past either line, and which.
func (t Threshold) Crossed(v float64) (string, float64, bool) {
	if t.Below != nil && v < *t.Below {
		return "below", *t.Below, true
	}
	if t.Above != nil && v > *t.Above {
		return "above", *t.Above, true
	}
	return "", 0, false
}

// validateWhen checks a threshold names a stat and draws a line.
func (s Schedule) validateWhen() error {
	t := s.When
	switch {
	case t == nil:
		return nil
	case s.Burst != nil:
		// A burst decides per recipient and an alert decides for the run.
		// Which recipient's figure would a run of five thousand wait on?
		return fmt.Errorf("%w: schedule %q has both when: and burst:, and a run can wait on one figure, not one per recipient",
			ErrInvalid, s.Name)
	case t.Stat == "":
		return fmt.Errorf("%w: schedule %q has when: but names no stat", ErrInvalid, s.Name)
	case t.Below == nil && t.Above == nil:
		return fmt.Errorf("%w: schedule %q waits on %q but sets neither below nor above",
			ErrInvalid, s.Name, t.Stat)
	case t.Below != nil && t.Above != nil && *t.Below >= *t.Above:
		// Below 100 or above 50 is every number there is: a schedule that
		// always sends, written as one that sometimes does.
		return fmt.Errorf("%w: schedule %q sends below %v or above %v, which is every figure",
			ErrInvalid, s.Name, *t.Below, *t.Above)
	}
	return nil
}
