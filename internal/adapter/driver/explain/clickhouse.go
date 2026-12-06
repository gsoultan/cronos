// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// ClickHouse plans, from EXPLAIN json = 1, indexes = 1: parts and granules read.

package explain

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"

	"github.com/gsoultan/cronos/internal/core/workload"
)

type clickhouse struct{}

type chNode struct {
	NodeType    string    `json:"Node Type"`
	Description string    `json:"Description"`
	Indexes     []chIndex `json:"Indexes"`
	Plans       []chNode  `json:"Plans"`
}

type chIndex struct {
	Type            string   `json:"Type"`
	Keys            []string `json:"Keys"`
	Condition       string   `json:"Condition"`
	InitialParts    int64    `json:"Initial Parts"`
	SelectedParts   int64    `json:"Selected Parts"`
	InitialGranules int64    `json:"Initial Granules"`
	SelectedGranule int64    `json:"Selected Granules"`
}

func (clickhouse) plan(ctx context.Context, db *sql.DB, statement string, args []any) ([]workload.Node, []workload.Missing, error) {
	rows, err := db.QueryContext(ctx, "EXPLAIN json = 1, indexes = 1 "+statement, args...)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	var b strings.Builder
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			return nil, nil, err
		}
		b.WriteString(line)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	return parseClickHouse([]byte(b.String()))
}

func parseClickHouse(raw []byte) ([]workload.Node, []workload.Missing, error) {
	var doc []struct {
		Plan chNode `json:"Plan"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, nil, err
	}
	var out []workload.Node
	for _, d := range doc {
		out = walkClickHouse(d.Plan, 0, out)
	}
	return out, nil, nil
}

func walkClickHouse(n chNode, depth int, out []workload.Node) []workload.Node {
	node := workload.Node{Depth: depth, Op: n.NodeType}
	if strings.HasPrefix(n.NodeType, "ReadFrom") && n.Description != "" {
		node.Table = n.Description[strings.LastIndexByte(n.Description, '.')+1:]
		readClickHouseIndexes(&node, n.Indexes)
	}
	out = append(out, node)
	for _, c := range n.Plans {
		out = walkClickHouse(c, depth+1, out)
	}
	return out
}

// readClickHouseIndexes takes the parts and granules from the first index
// step and the selected counts from the last, so the node says how much of
// the table all of them together left to read.
func readClickHouseIndexes(node *workload.Node, idx []chIndex) {
	var conds []string
	for i, x := range idx {
		if i == 0 {
			node.PartsTotal, node.GranulesTotal = x.InitialParts, x.InitialGranules
		}
		node.PartsRead, node.GranulesRead = x.SelectedParts, x.SelectedGranule
		if x.SelectedGranule < x.InitialGranules || x.SelectedParts < x.InitialParts {
			node.KeyUsed = append(node.KeyUsed, strings.ToLower(x.Type))
		}
		if x.Condition != "" && x.Condition != "true" {
			conds = append(conds, x.Condition)
		}
		if x.Type == "PrimaryKey" && len(x.Keys) > 0 {
			node.Index = strings.Join(x.Keys, ", ")
		}
	}
	node.Condition = strings.Join(conds, " and ")
	node.Full = node.GranulesTotal > 0 && node.GranulesRead >= node.GranulesTotal
}

func (clickhouse) tables(ctx context.Context, db *sql.DB, names []string) ([]workload.Table, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT t.database, t.name, toInt64(ifNull(t.total_rows, 0)), toInt64(ifNull(t.total_bytes, 0)),
		       t.engine, t.sorting_key, t.primary_key, t.partition_key,
		       toInt64((SELECT count() FROM system.parts p WHERE p.database = t.database AND p.table = t.name AND p.active)),
		       toInt64((SELECT uniqExact(partition) FROM system.parts p WHERE p.database = t.database AND p.table = t.name AND p.active))
		FROM system.tables t
		WHERE t.database = currentDatabase() AND t.name IN (`+marks(len(names), "?")+`)`, anys(names)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []workload.Table
	for rows.Next() {
		var t workload.Table
		if err := rows.Scan(&t.Schema, &t.Name, &t.Rows, &t.Bytes, &t.Engine, &t.SortKey,
			&t.PrimaryKey, &t.PartitionKey, &t.Parts, &t.Partitions); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}
