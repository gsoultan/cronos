// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// SQLite's plan, read from an in-memory database every run.

package explain_test

import (
	"database/sql"
	"testing"
)

func TestSQLiteSaysTheFilterScansAndTheKeySearches(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	exec(t, db, `CREATE TABLE orders (id INTEGER PRIMARY KEY, customer_id INT, region TEXT)`,
		`CREATE INDEX orders_customer ON orders (customer_id)`)
	scan := scanOf(t, inspect(t, "sqlite", db, `SELECT count(*) FROM orders WHERE region = ?`, "EMEA"), "orders")
	if !scan.Full {
		t.Fatalf("want a scan, got %+v", scan)
	}
	in := inspect(t, "sqlite", db, `SELECT * FROM orders WHERE customer_id = ?`, 7)
	seek := scanOf(t, in, "orders")
	if seek.Full || seek.Index != "orders_customer" || !has(seek.Columns, "customer_id") {
		t.Fatalf("want the customer index, got %+v", seek)
	}
	if tb := tableOf(t, in, "orders"); len(tb.Indexes) != 1 || tb.Indexes[0].Columns[0] != "customer_id" {
		t.Fatalf("catalogue: %+v", tb)
	}
}
