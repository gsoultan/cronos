// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// MySQL plans, from EXPLAIN FORMAT=JSON, walked for every table access.

package explain

import (
	"context"
	"database/sql"
	"encoding/json"
	"sort"
	"strconv"

	"github.com/gsoultan/cronos/internal/core/workload"
)

type mysql struct{}

func (mysql) plan(ctx context.Context, db *sql.DB, statement string, args []any) ([]workload.Node, []workload.Missing, error) {
	var raw string
	if err := db.QueryRowContext(ctx, "EXPLAIN FORMAT=JSON "+statement, args...).Scan(&raw); err != nil {
		return nil, nil, err
	}
	return parseMySQL([]byte(raw))
}

// parseMySQL walks the document for every "table" object: MySQL nests them
// under nested_loop, grouping_operation, ordering_operation and derived
// tables, and the table accesses are what the rules ask about.
func parseMySQL(raw []byte) ([]workload.Node, []workload.Missing, error) {
	var doc any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, nil, err
	}
	var out []workload.Node
	walkMySQL(doc, 0, &out)
	return out, nil, nil
}

func walkMySQL(v any, depth int, out *[]workload.Node) {
	switch x := v.(type) {
	case []any:
		for _, e := range x {
			walkMySQL(e, depth, out)
		}
	case map[string]any:
		if t, ok := x["table"].(map[string]any); ok {
			*out = append(*out, mysqlNode(t, depth))
		}
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			walkMySQL(x[k], depth+1, out)
		}
	}
}

func mysqlNode(t map[string]any, depth int) workload.Node {
	access, _ := t["access_type"].(string)
	name, _ := t["table_name"].(string)
	key, _ := t["key"].(string)
	cond, _ := t["attached_condition"].(string)
	n := workload.Node{
		Depth: depth, Op: "table " + access, Table: name, Index: key,
		Full: access == "ALL" || access == "index", Condition: cond,
		Examined: number(t["rows_examined_per_scan"]),
		Rows:     number(t["rows_produced_per_join"]),
	}
	if c, ok := t["cost_info"].(map[string]any); ok {
		n.Cost = number(c["prefix_cost"])
	}
	return n
}

// number reads MySQL's numbers, which arrive as numbers or as strings
// depending on the field and the version.
func number(v any) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case string:
		f, _ := strconv.ParseFloat(x, 64)
		return f
	}
	return 0
}
