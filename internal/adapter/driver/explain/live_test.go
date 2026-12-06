// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Live tests: each database plans a slow filter, and the inspector reads it.

package explain_test

import (
	"context"
	"database/sql"
	"os"
	"strings"
	"testing"

	_ "github.com/gsoultan/caduceus/clickhouse/stdlib"
	_ "github.com/gsoultan/caduceus/mssql/stdlib"
	_ "github.com/gsoultan/caduceus/mysql/stdlib"
	_ "github.com/gsoultan/caduceus/stdlib"
	_ "modernc.org/sqlite"

	"github.com/gsoultan/cronos/internal/adapter/driver/explain"
	"github.com/gsoultan/cronos/internal/core/workload"
)

// live opens the database an environment variable names, or skips.
func live(t *testing.T, env, name string) *sql.DB {
	t.Helper()
	dsn := os.Getenv(env)
	if dsn == "" {
		t.Skipf("%s is not set", env)
	}
	db, err := sql.Open(name, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func exec(t *testing.T, db *sql.DB, statements ...string) {
	t.Helper()
	for _, s := range statements {
		if _, err := db.Exec(s); err != nil {
			t.Fatalf("%s: %v", s, err)
		}
	}
}

func inspect(t *testing.T, driver string, db *sql.DB, statement string, args ...any) workload.Inspection {
	t.Helper()
	in, ok := explain.For(driver)
	if !ok {
		t.Fatalf("no inspector for %s", driver)
	}
	got, err := in.Inspect(context.Background(), db, statement, args)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// scanOf is the node that reads table, which every test expects to find.
func scanOf(t *testing.T, in workload.Inspection, table string) workload.Node {
	t.Helper()
	for _, n := range in.Nodes {
		if strings.EqualFold(n.Table, table) {
			return n
		}
	}
	t.Fatalf("no node reads %s in %+v", table, in.Nodes)
	return workload.Node{}
}

func tableOf(t *testing.T, in workload.Inspection, name string) workload.Table {
	t.Helper()
	for _, tb := range in.Tables {
		if strings.EqualFold(tb.Name, name) {
			return tb
		}
	}
	t.Fatalf("no table %s in %+v", name, in.Tables)
	return workload.Table{}
}

func has(cols []string, want string) bool {
	for _, c := range cols {
		if strings.EqualFold(c, want) {
			return true
		}
	}
	return false
}
