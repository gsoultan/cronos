// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Sample is one query a report ran: where, what shape, how long, how many rows.

package workload

import "time"

// Sample is one query a report ran.
type Sample struct {
	Org     string
	Project string
	// Source is the datasource that answered, by its name in the project.
	Source string
	// Driver is what the source speaks: postgres, mysql, clickhouse, …
	Driver string
	// Statement is the query's shape, literals removed. See Normalize.
	Statement string
	Labels    Labels

	Started time.Time
	// Took is from sending the statement to the last row being read and the
	// result closed: what somebody waiting on the block waited for.
	Took time.Duration
	Rows int64
	// Capped says the source's row cap cut the result short.
	Capped bool
	// Failed says the query returned an error; TimedOut that the error was
	// the statement timeout, which is the one worth a recommendation.
	Failed   bool
	TimedOut bool
}
