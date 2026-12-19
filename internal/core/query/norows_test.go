// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for the predicate a missing scope becomes, in every dialect.

package query

import (
	"strings"
	"testing"

	"github.com/gsoultan/cronos/internal/core/principal"
)

/*
A missing scope reads nothing in every database, rather than failing in one.

The predicate a missing scope becomes was the literal FALSE, and SQL Server has
no boolean literal: `WHERE (FALSE)` is error 4145, "an expression of non-boolean
type specified in a context where a condition is expected". It still read no
rows — a statement that does not run discloses nothing — but an embed token
without its claim answered a 500 rather than an empty report, and a confined
viewer with no matching scope key could not open the report at all. Found by the
row-level security sample, whose --check asks exactly that of each database.
*/
func TestAMissingScopeIsAConditionEveryDialectParses(t *testing.T) {
	customer := principal.Principal{Subject: "c", OrgID: "acme", ProjectID: "finance"}
	for name, d := range map[string]Dialect{
		"sqlite": SQLite{}, "postgres": Postgres{}, "mysql": MySQL{},
		"sqlserver": SQLServer{}, "clickhouse": ClickHouse{},
		"bigquery": BigQuery{}, "snowflake": Snowflake{},
	} {
		p, err := NewBuilder(d).Build(invoices(), map[string]any{
			"from": "2026-01-01", "to": "2026-12-31",
		}, customer)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		where := p.SQL()[strings.LastIndex(p.SQL(), "WHERE"):]
		if strings.Contains(strings.ToUpper(where), "FALSE") {
			t.Errorf("%s: a boolean literal, which SQL Server cannot parse:\n%s", name, where)
		}
		if !strings.Contains(where, "("+noRows+")") {
			t.Errorf("%s: the scope's predicate was not replaced:\n%s", name, where)
		}
	}
}
