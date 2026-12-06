// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Timetable lists an organization's schedules and when they fire.

package workload

import (
	"time"

	"github.com/gsoultan/cronos/internal/core/advice"
)

// Timetable lists every schedule in org's projects with its firings from
// now through the week ahead, for the stagger rule. A schedule whose cron or
// timezone does not parse is left out.
type Timetable interface {
	Scheduled(org string, from time.Time) []advice.Scheduled
}
