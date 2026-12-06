// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Inspection is what a database said about one slow statement: its plan and tables.

package workload

import "time"

/*
Inspection is what a database said about one slow statement.

Read from the database while the statement's own values were still in hand,
because a plan for "region = ?" is not the plan for "region = 'EMEA'" — and
kept with those values normalized out of every condition, so storing it keeps
nothing a reader asked about.
*/
type Inspection struct {
	Org         string    `json:"-"`
	Project     string    `json:"project"`
	Source      string    `json:"source"`
	Driver      string    `json:"driver"`
	Fingerprint string    `json:"fingerprint"`
	ReadAt      time.Time `json:"readAt"`
	// TookMS is how long the run that prompted this took.
	TookMS  float64   `json:"tookMs"`
	Nodes   []Node    `json:"nodes"`
	Tables  []Table   `json:"tables"`
	Missing []Missing `json:"missing,omitempty"`
	// Error is why the plan could not be read, kept so a page can say so
	// rather than showing nothing.
	Error string `json:"error,omitempty"`
}

// TableNames are the tables the plan reads, in plan order, each once.
func (in Inspection) TableNames() []string {
	var out []string
	seen := map[string]bool{}
	for _, n := range in.Nodes {
		if n.Table != "" && !seen[n.Table] {
			seen[n.Table] = true
			out = append(out, n.Table)
		}
	}
	return out
}
