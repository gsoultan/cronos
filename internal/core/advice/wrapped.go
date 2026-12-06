// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// The rewrite rules: a filtered column wrapped in a function, and SQL Server's
// implicit conversions.

package advice

import (
	"fmt"
	"strings"

	"github.com/gsoultan/cronos/internal/core/workload"
)

// dateFuncs truncate or convert a date, which a range on the bare column says
// the same way without hiding it from an index.
var dateFuncs = map[string]bool{"date_trunc": true, "date": true, "year": true, "month": true,
	"todate": true, "tostartofmonth": true, "tostartofday": true, "datepart": true, "extract": true,
	"cast": true, "convert": true, "trunc": true}

// wrappedRule flags a full scan whose filter wraps a column in a function,
// which no plain index on the column can serve.
func wrappedRule(s subject) []Recommendation {
	var out []Recommendation
	for _, n := range s.plan.Nodes {
		t, ok := s.table(n.Table)
		if !ok || !n.Full || t.Rows < MinRows {
			continue
		}
		for _, f := range s.on(t) {
			if f.Func == "" || f.Func == "convert_implicit" {
				continue
			}
			out = append(out, wrapped(s, t, f))
			break
		}
	}
	return out
}

func wrapped(s subject, t workload.Table, f filter) Recommendation {
	ev := []Check{{Name: "Column wrapped in a function", Passed: true,
		Detail: fmt.Sprintf("The filter compares %s(%s), so an index on %s cannot be used and every row is read.", f.Func, f.Column, f.Column)}}
	fix := Fix{Notes: []string{fmt.Sprintf("Compare %s itself to a range instead: %s >= start AND %s < end.", f.Column, f.Column, f.Column)}}
	if !dateFuncs[f.Func] && (s.q.Driver == "postgres" || s.q.Driver == "pgx") {
		name := quote("postgres", indexName(t.Name, f.Func, f.Column))
		fix = Fix{SQL: fmt.Sprintf("CREATE INDEX CONCURRENTLY %s ON %s ((%s(%s)));", name,
			qualified("postgres", t.Schema, t.Name), f.Func, quote("postgres", f.Column)), Online: true,
			Notes: []string{"An expression index serves the filter exactly as written."}}
	}
	title := fmt.Sprintf("Filter on %s without %s()", f.Column, f.Func)
	return s.recommend(Rewrite, t.Name, title, ev, fix, s.q.P95MS*0.3)
}

// implicitRule flags SQL Server converting a column to compare it, which
// turns a seek into a scan: a varchar column compared to an nvarchar value.
func implicitRule(s subject) []Recommendation {
	for _, n := range s.plan.Nodes {
		if !strings.Contains(n.Condition, "convert_implicit") {
			continue
		}
		col := ""
		for _, f := range filters("select 1 where " + n.Condition) {
			if f.Func == "convert_implicit" {
				col = f.Column
			}
		}
		ev := []Check{{Name: "Implicit conversion", Passed: true,
			Detail: fmt.Sprintf("SQL Server converts %s on every row to compare it, so no index on it can seek.", col)}}
		fix := Fix{Notes: []string{
			fmt.Sprintf("Make %s and the value it is compared with the same type: an nvarchar column, or a varchar parameter.", col),
			"Changing a column's type rewrites the table; test it on a copy first."}}
		return []Recommendation{s.recommend(Rewrite, n.Table, "Compare "+col+" without converting it", ev, fix, s.q.P95MS*0.5)}
	}
	return nil
}
