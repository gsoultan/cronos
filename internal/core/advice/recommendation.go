// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Recommendation is one change to make, with its evidence and what it saves.

package advice

// Severity orders recommendations by how much they matter.
type Severity string

const (
	High   Severity = "high"
	Medium Severity = "medium"
	Low    Severity = "low"
)

// Recommendation is one change to make, with its evidence and what it saves.
//
// One per change, not per statement: an index that helps three statements is
// one recommendation naming all three, with their savings added.
type Recommendation struct {
	ID       string   `json:"id"`
	Kind     Kind     `json:"kind"`
	Severity Severity `json:"severity"`
	Title    string   `json:"title"`
	Project  string   `json:"project"`
	Source   string   `json:"source"`
	Driver   string   `json:"driver"`
	Table    string   `json:"table,omitempty"`
	// Statements are the fingerprints of the statements it helps, and
	// Reports the reports they run for.
	Statements []string `json:"statements"`
	Reports    []string `json:"reports"`
	// Database is the physical database the change is made on, named by
	// its driver, host and database and never its credentials. Projects
	// are each project's part in it, where several read that database.
	Database string  `json:"database"`
	Projects []Share `json:"projects"`
	// OtherProjects counts the projects it also helps that the reader
	// cannot see: a number, never their names, reports or statements.
	OtherProjects int     `json:"otherProjects,omitempty"`
	Evidence      []Check `json:"evidence"`
	// Runnable says Cronos may run the fix on this database for this reader:
	// the fix can run online in one go, a source reading the database allows
	// schema changes, and the reader administers the organization.
	Runnable bool `json:"runnable,omitempty"`
	Fix      Fix  `json:"fix"`
	// Moves are the schedules a stagger would start later, the reader's own.
	Moves  []Move `json:"moves,omitempty"`
	Saving Saving `json:"saving"`
}
