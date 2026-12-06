// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// SQL Server plans, from SHOWPLAN_XML, including its own missing-index hints.

package explain

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"strings"

	"github.com/gsoultan/cronos/internal/core/workload"
)

type sqlserver struct{}

/*
plan asks for the estimated plan on one connection.

SHOWPLAN_XML is a session setting and has to be the only statement in its
batch, so it is set, the statement is sent — and not executed, which is what
the setting does — and it is unset, all on a connection held for the purpose.
The connection is closed rather than returned to the pool if unsetting fails,
because the next report to borrow it would get a plan instead of rows.
*/
func (sqlserver) plan(ctx context.Context, db *sql.DB, statement string, args []any) ([]workload.Node, []workload.Missing, error) {
	batch, err := inlineSQLServer(statement, args)
	if err != nil {
		return nil, nil, err
	}
	conn, err := db.Conn(ctx)
	if err != nil {
		return nil, nil, err
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, "SET SHOWPLAN_XML ON"); err != nil {
		return nil, nil, err
	}
	var raw string
	qerr := conn.QueryRowContext(ctx, batch).Scan(&raw)
	if _, err := conn.ExecContext(context.WithoutCancel(ctx), "SET SHOWPLAN_XML OFF"); err != nil {
		_ = conn.Raw(func(any) error { return driver.ErrBadConn })
		return nil, nil, err
	}
	if qerr != nil {
		return nil, nil, qerr
	}
	return parseSQLServer([]byte(raw))
}

func unbracket(s string) string { return strings.Trim(s, "[]") }
