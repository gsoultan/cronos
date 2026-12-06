// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Postgres plans, from EXPLAIN (FORMAT JSON), and its catalogue.

package explain

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"

	"github.com/gsoultan/cronos/internal/core/workload"
)

type postgres struct{}

type pgNode struct {
	NodeType  string   `json:"Node Type"`
	Relation  string   `json:"Relation Name"`
	Index     string   `json:"Index Name"`
	PlanRows  float64  `json:"Plan Rows"`
	TotalCost float64  `json:"Total Cost"`
	Filter    string   `json:"Filter"`
	IndexCond string   `json:"Index Cond"`
	Recheck   string   `json:"Recheck Cond"`
	Plans     []pgNode `json:"Plans"`
}

func (postgres) plan(ctx context.Context, db *sql.DB, statement string, args []any) ([]workload.Node, []workload.Missing, error) {
	var raw string
	if err := db.QueryRowContext(ctx, "EXPLAIN (FORMAT JSON) "+statement, args...).Scan(&raw); err != nil {
		return nil, nil, err
	}
	return parsePostgres([]byte(raw))
}

func parsePostgres(raw []byte) ([]workload.Node, []workload.Missing, error) {
	var doc []struct {
		Plan pgNode `json:"Plan"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, nil, err
	}
	var out []workload.Node
	for _, d := range doc {
		out = walkPostgres(d.Plan, 0, out)
	}
	return out, nil, nil
}

func walkPostgres(n pgNode, depth int, out []workload.Node) []workload.Node {
	cond := n.Filter
	if n.IndexCond != "" && n.Filter != "" {
		cond = n.IndexCond + " and " + n.Filter
	} else if n.IndexCond != "" {
		cond = n.IndexCond
	} else if cond == "" {
		cond = n.Recheck
	}
	index := n.Index
	if index == "" && n.Relation != "" {
		index = bitmapIndex(n.Plans)
	}
	out = append(out, workload.Node{
		Depth: depth, Op: n.NodeType, Table: n.Relation, Index: index,
		Full: strings.HasSuffix(n.NodeType, "Seq Scan"),
		Rows: n.PlanRows, Cost: n.TotalCost, Condition: cond,
	})
	for _, c := range n.Plans {
		out = walkPostgres(c, depth+1, out)
	}
	return out
}

// bitmapIndex is the index a Bitmap Heap Scan reads through, which Postgres
// names on the Bitmap Index Scan beneath it rather than on the scan itself.
func bitmapIndex(children []pgNode) string {
	for _, c := range children {
		if c.Index != "" {
			return c.Index
		}
		if i := bitmapIndex(c.Plans); i != "" {
			return i
		}
	}
	return ""
}
