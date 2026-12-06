// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// How fast a table changes, and what the summary rule says about it.

package advice

import (
	"fmt"
	"time"

	"github.com/gsoultan/cronos/internal/core/workload"
)

const (
	// quietFor is how long since the last write a table counts as quiet.
	quietFor = time.Hour
	// quietShare is the share of a table rewritten in an hour under which
	// it counts as quiet.
	quietShare = 0.01
)

// maintained says the database keeps the summary current as rows arrive, so
// how fast the table changes does not matter: ClickHouse's materialized view,
// SQL Server's indexed view.
func maintained(driver string) bool {
	switch driver {
	case "clickhouse", "sqlserver", "mssql":
		return true
	}
	return false
}

// freshness is what the summary rule found about how fast t changes, and
// whether it changes too fast for a summary refreshed now and then.
func freshness(s subject, t workload.Table) (Check, bool) {
	const name = "Changes slowly"
	if maintained(s.q.Driver) {
		return Check{Name: name, Passed: true,
			Detail: "The database updates the summary as rows are written, so it is never behind the table."}, false
	}
	now := s.now.Now
	if t.Written != nil {
		age := now.Sub(*t.Written)
		quiet := age >= quietFor
		return Check{Name: name, Passed: quiet,
			Detail: fmt.Sprintf("%s was last written %s ago.", t.Name, since(age))}, !quiet
	}
	if t.Changed != nil && t.Analyzed != nil && t.Rows > 0 {
		hours := max(now.Sub(*t.Analyzed).Hours(), 1)
		share := float64(*t.Changed) / hours / float64(t.Rows)
		quiet := share < quietShare
		about := "About " + percent(share)
		if share < 0.001 {
			about = "Less than 0.1%"
		}
		return Check{Name: name, Passed: quiet,
			Detail: fmt.Sprintf("%s of %s's rows are written in an hour.", about, t.Name)}, !quiet
	}
	return Check{Name: name, Passed: false,
		Detail: "The database does not say how often " + t.Name + " is written. Refresh the summary as often as the reports need it current."}, false
}

// since is a duration a reader can take in at a glance.
func since(d time.Duration) string {
	switch {
	case d >= 48*time.Hour:
		return fmt.Sprintf("%d days", int(d.Hours()/24))
	case d >= 2*time.Hour:
		return fmt.Sprintf("%d hours", int(d.Hours()))
	case d >= 2*time.Minute:
		return fmt.Sprintf("%d minutes", int(d.Minutes()))
	}
	return "moments"
}
