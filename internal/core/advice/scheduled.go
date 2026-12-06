// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Scheduled is a schedule as the stagger rule reads it.

package advice

import "time"

// Scheduled is one project's schedule and when it fires in the week ahead.
type Scheduled struct {
	Project  string
	Name     string
	Title    string
	Report   string
	Cron     string
	Timezone string
	// Fires are its firings in the week ahead, worked out in its own zone.
	Fires []time.Time
}
