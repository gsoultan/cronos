// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Instance is one cronos server, as its own heartbeat describes it.

package update

import "time"

// Heartbeat states.
const (
	// Serving is an ordinary running server.
	Serving = "serving"
	// Probation is a new build that has not yet been up long enough.
	Probation = "probation"
	// Returned is an old build that a failed new one went back to.
	Returned = "returned"
	// Restarting is a server draining to become another build.
	Restarting = "restarting"
)

/*
Instance is a server. ID is stable across restarts — it is kept in the state
directory — so a rollout can tell that the server it asked to restart came
back, on which version, and whether it is healthy.
*/
type Instance struct {
	ID      string    `json:"id"`
	Host    string    `json:"host"`
	Version string    `json:"version"`
	How     string    `json:"how"`
	Started time.Time `json:"started"`
	Seen    time.Time `json:"seen"`
	State   string    `json:"state"`
	// Detail says why, for Returned.
	Detail string `json:"detail,omitempty"`
}

// Alive says whether the heartbeat is recent.
func (i Instance) Alive(now time.Time) bool { return now.Sub(i.Seen) < aliveFor }

// aliveFor is how stale a heartbeat may be before the server counts as gone.
const aliveFor = 45 * time.Second
