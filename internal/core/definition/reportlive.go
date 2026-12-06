// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// How often an open report updates itself.

package definition

import (
	"fmt"
	"time"
)

/*
DefaultLive is how often a report left open runs again, when it does not say.

A dashboard on a wall is read by people walking past who assume it is current,
and thirty seconds is current to them. Every open screen is one query per
interval against the report's sources, so a report over a warehouse that bills
by the scan can ask for less.
*/
const DefaultLive = 30 * time.Second

// MinLive is the least a report may ask for: below it, a room of screens is a
// load test on somebody's database.
const MinLive = 10 * time.Second

// LiveEvery is how often an open view of the report should run it again.
func (r Report) LiveEvery() time.Duration {
	if r.Live > 0 {
		return time.Duration(r.Live)
	}
	return DefaultLive
}

func (r Report) validateLive() error {
	if r.Live < 0 || (r.Live > 0 && time.Duration(r.Live) < MinLive) {
		return fmt.Errorf("%w: report %q updates every %s, and the least is %s",
			ErrInvalid, r.Name, time.Duration(r.Live), MinLive)
	}
	return nil
}
