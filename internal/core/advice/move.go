// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Move is one schedule's proposed new time.

package advice

// Move is a schedule the stagger rule would start later. To is empty when the
// schedule's cron is not a plain minute and hour, and By says how far to move
// it by hand.
type Move struct {
	Schedule string `json:"schedule"`
	Title    string `json:"title,omitempty"`
	Cron     string `json:"cron"`
	To       string `json:"to,omitempty"`
	Timezone string `json:"timezone"`
	// By is how many minutes later it starts.
	By int `json:"byMinutes"`
}
