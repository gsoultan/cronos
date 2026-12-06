// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Inspector reads a statement's plan and tables for one kind of database.

package explain

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/gsoultan/cronos/internal/core/workload"
)

// reader is one database's way of answering. Unexported: the vendors are this
// package's business, and Inspector is the only thing anybody holds.
type reader interface {
	plan(ctx context.Context, db *sql.DB, statement string, args []any) ([]workload.Node, []workload.Missing, error)
	tables(ctx context.Context, db *sql.DB, names []string) ([]workload.Table, error)
}

// Timeout bounds one inspection: the plan and the catalogue reads together.
const Timeout = 10 * time.Second

// Inspector reads plans and tables for one kind of database.
type Inspector struct {
	driver string
	r      reader
}

// For is the inspector for a datasource's driver, and whether there is one.
func For(driver string) (Inspector, bool) {
	var r reader
	switch driver {
	case "postgres", "pgx":
		r = postgres{}
	case "mysql":
		r = mysql{}
	case "sqlserver", "mssql":
		r = sqlserver{}
	case "clickhouse":
		r = clickhouse{}
	case "sqlite":
		r = sqlite{}
	default:
		return Inspector{}, false
	}
	return Inspector{driver: driver, r: r}, true
}

// Inspect plans statement with its own arguments and reads the tables the plan
// names. The caller fills in whose it is; this says what the database said.
func (i Inspector) Inspect(ctx context.Context, db *sql.DB, statement string, args []any) (workload.Inspection, error) {
	ctx, cancel := context.WithTimeout(ctx, Timeout)
	defer cancel()
	nodes, missing, err := i.r.plan(ctx, db, statement, args)
	if err != nil {
		return workload.Inspection{}, fmt.Errorf("explain %s: %w", i.driver, err)
	}
	for k := range nodes {
		nodes[k].Condition = workload.Normalize(nodes[k].Condition)
		if len(nodes[k].Columns) == 0 {
			nodes[k].Columns = workload.ConditionColumns(nodes[k].Condition)
		}
	}
	in := workload.Inspection{Driver: i.driver, Nodes: nodes, Missing: missing}
	if names := in.TableNames(); len(names) > 0 {
		in.Tables, err = i.r.tables(ctx, db, names)
		if err != nil {
			return in, fmt.Errorf("explain %s: tables: %w", i.driver, err)
		}
	}
	return in, nil
}

// marks is n placeholders in a driver's style: "?" as it is, or a prefix
// numbered from 1, "$" for Postgres and "@p" for SQL Server.
func marks(n int, style string) string {
	out := ""
	for i := 0; i < n; i++ {
		if i > 0 {
			out += ", "
		}
		if style == "?" {
			out += "?"
		} else {
			out += fmt.Sprintf("%s%d", style, i+1)
		}
	}
	return out
}

func anys(names []string) []any {
	out := make([]any, len(names))
	for i, n := range names {
		out[i] = n
	}
	return out
}
