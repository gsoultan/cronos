// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Job is a query the platform cannot run itself, handed to the worker that can
// reach the source, and Answer is what comes back.

package worker

import "time"

/*
A datasource on Mulford's own network is reachable from the worker in that
network and from nowhere else: not from the platform, and not through any port
anybody opened. The worker dials out, so the platform asks through that
connection: it compiles the query as it always does, the worker runs it where
the database is and sends back the rows.

That is what lets the platform preview a report, test a source and render a
document against a database it will never be able to see.
*/

// Job kinds.
const (
	// KindQuery runs SQL the platform compiled.
	KindQuery = "query"
	// KindProbe asks whether the source is there, as the Test button does.
	KindProbe = "probe"
)

// Job is one question for one source of one project.
type Job struct {
	ID      string `json:"id"`
	Org     string `json:"org"`
	Project string `json:"project"`
	// Source is the datasource's name; the worker runs the job only against a
	// source that names it as the worker that reaches it.
	Source string `json:"source"`
	Kind   string `json:"kind"`
	SQL    string `json:"sql,omitempty"`
	Args   []Cell `json:"args,omitempty"`
}

// Answer is a job's result: the rows, or the reason there are none.
type Answer struct {
	Columns []string `json:"columns,omitempty"`
	Rows    [][]Cell `json:"rows,omitempty"`
	// Took is how long the source took, which the Test button shows.
	Took time.Duration `json:"took,omitempty"`
	// Error is the source's own sentence, already without its password.
	Error string `json:"error,omitempty"`
}
