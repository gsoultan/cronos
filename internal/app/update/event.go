// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Event is one line of the update history.

package update

import "time"

// Outcomes an event records.
const (
	Checked    = "checked"
	PolicySet  = "policy"
	Started    = "started"
	Done       = "done"
	RolledBack = "rolled-back"
	Failed     = "failed"
)

/*
Event is something that happened to the deployment's version.

Kept apart from the audit log because the audit sink may be a log line on
stdout, and "when did we go to 2.2 and who did it" is a question the Updates
page answers from its own table.
*/
type Event struct {
	ID      string    `json:"id"`
	At      time.Time `json:"at"`
	From    string    `json:"from"`
	To      string    `json:"to"`
	Outcome string    `json:"outcome"`
	By      string    `json:"by"`
	Detail  string    `json:"detail,omitempty"`
}
