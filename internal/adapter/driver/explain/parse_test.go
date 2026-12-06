// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Each vendor's plan document, captured from a real server, read without one.

package explain

import (
	"os"
	"testing"

	"github.com/gsoultan/cronos/internal/core/workload"
)

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	raw, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func reads(t *testing.T, nodes []workload.Node, table string) workload.Node {
	t.Helper()
	for _, n := range nodes {
		if n.Table == table {
			return n
		}
	}
	t.Fatalf("no node reads %s: %+v", table, nodes)
	return workload.Node{}
}

func TestParsePostgres(t *testing.T) {
	nodes, _, err := parsePostgres(fixture(t, "postgres.json"))
	if err != nil {
		t.Fatal(err)
	}
	if n := reads(t, nodes, "explain_orders"); !n.Full || n.Rows == 0 || n.Cost == 0 || n.Condition == "" {
		t.Fatalf("%+v", n)
	}
}

func TestParseMySQL(t *testing.T) {
	nodes, _, err := parseMySQL(fixture(t, "mysql.json"))
	if err != nil {
		t.Fatal(err)
	}
	if n := reads(t, nodes, "explain_orders"); !n.Full || n.Examined == 0 || n.Condition == "" {
		t.Fatalf("%+v", n)
	}
}

func TestParseClickHouse(t *testing.T) {
	nodes, _, err := parseClickHouse(fixture(t, "clickhouse.json"))
	if err != nil {
		t.Fatal(err)
	}
	n := reads(t, nodes, "explain_orders")
	if n.Full || n.GranulesRead == 0 || n.GranulesRead >= n.GranulesTotal || n.Index == "" {
		t.Fatalf("the sort key should skip granules: %+v", n)
	}
}

func TestParseSQLServer(t *testing.T) {
	nodes, missing, err := parseSQLServer(fixture(t, "sqlserver.xml"))
	if err != nil {
		t.Fatal(err)
	}
	if n := reads(t, nodes, "explain_orders"); !n.Full || n.Examined != 60000 || n.Condition == "" {
		t.Fatalf("%+v", n)
	}
	if len(missing) != 1 || missing[0].Table != "explain_orders" || missing[0].Equality[0] != "region" ||
		len(missing[0].Include) == 0 || missing[0].Impact <= 0 {
		t.Fatalf("missing index: %+v", missing)
	}
}

func TestParseSQLite(t *testing.T) {
	nodes := parseSQLite([]string{"SCAN TABLE orders", "SEARCH orders USING INDEX by_customer (customer_id=?)", "USE TEMP B-TREE FOR GROUP BY"})
	if !nodes[0].Full || nodes[0].Table != "orders" {
		t.Fatalf("old-style scan: %+v", nodes[0])
	}
	if nodes[1].Full || nodes[1].Index != "by_customer" || nodes[1].Condition != "customer_id=?" {
		t.Fatalf("search: %+v", nodes[1])
	}
	if nodes[2].Table != "" {
		t.Fatalf("a step that reads no table: %+v", nodes[2])
	}
}

func TestSQLServerArgumentsBecomeQuotedLiterals(t *testing.T) {
	got, err := inlineSQLServer("SELECT * FROM t WHERE a = @p1 AND b = @p10 AND c = @p2",
		[]any{"O'Brien'; DROP TABLE t; --", 2, nil, 4, 5, 6, 7, 8, 9, int64(10)})
	if err != nil {
		t.Fatal(err)
	}
	want := "SELECT * FROM t WHERE a = N'O''Brien''; DROP TABLE t; --' AND b = 10 AND c = 2"
	if got != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}
	if _, err := inlineSQLServer("SELECT @p1", []any{struct{}{}}); err == nil {
		t.Fatal("a value with no literal form should be refused")
	}
}

func TestParseClickHouseReadThroughAProjection(t *testing.T) {
	raw := []byte(`[{"Plan": {"Node Type": "ReadFromMergeTree", "Description": "p_sku", "Indexes": [
		{"Type": "PrimaryKey", "Keys": ["sku"], "Condition": "(sku in ['S-42', 'S-42'])",
		 "Initial Parts": 2, "Selected Parts": 2, "Initial Granules": 184, "Selected Granules": 2}]}}]`)
	nodes, _, err := parseClickHouse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if n := nodes[0]; n.Table != "" || n.Index != "projection p_sku" || n.Full || n.GranulesRead != 2 {
		t.Fatalf("%+v", n)
	}
}
