// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Rollout is one update in progress: which servers, in which order, how far.

package update

import "time"

// Rollout phases.
const (
	Running = "running"
	// Finished and Halted end a rollout; Done and Failed are event outcomes.
	Finished = "finished"
	Halted   = "halted"
)

// Step states.
const (
	Waiting  = "waiting"
	Updating = "updating"
	Healthy  = "healthy"
	// Deploy is a server the rollout cannot restart itself (a container):
	// it waits for whatever deploys it to bring it up on the target.
	Deploy  = "deploy"
	Skipped = "skipped"
	Broken  = "failed"
)

/*
Rollout moves the servers to one version, one at a time.

Kept in the store, not in the memory of the server that started it, because
that server restarts in the middle — it is usually the first one moved. Every
server reads it on each tick and does its own part: the one whose turn it is
backs up (if first), stages and restarts; any server that sees the one being
moved come back healthy marks the step done. A revision on the row makes each
of those a compare-and-swap, so two servers never both take the same turn.
*/
type Rollout struct {
	Target  string    `json:"target"`
	From    string    `json:"from"`
	By      string    `json:"by"`
	Started time.Time `json:"started"`
	Phase   string    `json:"phase"`
	Steps   []Step    `json:"steps"`
	Backup  string    `json:"backup,omitempty"`
	Detail  string    `json:"detail,omitempty"`
	// EventID ties the history's line to this rollout.
	EventID string `json:"eventId"`
}

// Step is one server's part.
type Step struct {
	Instance string    `json:"instance"`
	Host     string    `json:"host"`
	How      string    `json:"how"`
	State    string    `json:"state"`
	Since    time.Time `json:"since"`
	Detail   string    `json:"detail,omitempty"`
}

// next is the index of the step whose turn it is, or -1 when none is left.
func (r Rollout) next() int {
	for i, s := range r.Steps {
		if s.State != Healthy && s.State != Skipped {
			return i
		}
	}
	return -1
}
