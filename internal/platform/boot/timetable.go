// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// The schedules of each served project, and when they fire, for the stagger rule.

package boot

import (
	"time"

	"github.com/gsoultan/cronos/internal/app/schedule"
	"github.com/gsoultan/cronos/internal/core/advice"
)

// maxFires bounds the firings read for one schedule: every minute for a week.
const maxFires = 7 * 24 * 60

// Scheduled is every schedule of org's served projects, with its firings in
// the week from from. One that does not parse is left out; the scheduler
// already says why.
func (l locations) Scheduled(org string, from time.Time) []advice.Scheduled {
	var out []advice.Scheduled
	for _, rt := range l {
		o, project := rt.serving()
		if o != org || rt.repo == nil {
			continue
		}
		for _, s := range rt.repo.Schedules() {
			p, err := schedule.Parse(s)
			if err != nil {
				continue
			}
			out = append(out, advice.Scheduled{Project: project, Name: s.Name, Title: s.Title,
				Report: s.Report, Cron: s.Cron, Timezone: s.Timezone, Fires: fires(p, from)})
		}
	}
	return out
}

func fires(p schedule.Plan, from time.Time) []time.Time {
	end := from.Add(7 * 24 * time.Hour)
	var out []time.Time
	for t := p.Next(from); !t.IsZero() && t.Before(end) && len(out) < maxFires; t = p.Next(t) {
		out = append(out, t)
	}
	return out
}
