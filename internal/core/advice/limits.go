// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// The limits rule: statements that time out or hit the row cap.

package advice

import "fmt"

// limitsRule reports a statement whose runs time out or are cut at the row
// cap. Not a database change: the report asks for too much, or the source's
// limits are too tight for it.
func limitsRule(s subject) []Recommendation {
	if s.q.Timeouts == 0 && s.q.Capped == 0 {
		return nil
	}
	var ev []Check
	var notes []string
	if s.q.Timeouts > 0 {
		ev = append(ev, Check{Name: "Times out", Passed: true,
			Detail: fmt.Sprintf("%d of %d runs hit the statement timeout.", s.q.Timeouts, s.q.Runs)})
		notes = append(notes, "Fix the plan first if another recommendation names this statement; otherwise raise the source's timeout or give the report a narrower default filter.")
	}
	if s.q.Capped > 0 {
		ev = append(ev, Check{Name: "Hits the row cap", Passed: true,
			Detail: fmt.Sprintf("%d of %d runs stopped at the row cap.", s.q.Capped, s.q.Runs)})
		notes = append(notes, "A block that needs more rows than the cap usually wants them summed: aggregate in the dataset, or page the table.")
	}
	r := s.recommend(Limit, "", "Runs that time out or are cut short", ev, Fix{Notes: notes}, 0)
	if s.q.Runs > 0 && float64(s.q.Timeouts)/float64(s.q.Runs) >= 0.1 {
		r.Severity = High
	}
	return []Recommendation{r}
}
