// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Snowflake's own driver, registered as cronos-snowflake with its column names
// given back in the case the dataset wrote them.

package snowflake

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"strings"

	"github.com/snowflakedb/gosnowflake/v2"
)

// Name is what a Snowflake source is opened with.
const Name = "cronos-snowflake"

func init() {
	sql.Register(Name, Lowered{Driver: gosnowflake.SnowflakeDriver{}})
}

/*
Lowered is a driver whose result columns come back lower case.

Snowflake folds an unquoted identifier to upper case, so `SELECT region, total
FROM …` answers with columns REGION and TOTAL. A dataset's fields are lower
case by rule, and cronos reads a row by its field names in more places than
one: a burst binds {{ .row.email }}, a table names its columns. Read through
Snowflake's own driver, every one of those found nothing.

So a column whose name is all upper case is given back in lower case, and any
other is left alone: one an author quoted as "Revenue" meant that spelling.
Wrapped here rather than fixed in the executor, so the rule applies to this
database and no other.
*/
type Lowered struct{ Driver driver.Driver }

// Open opens a connection through the wrapped driver.
func (d Lowered) Open(dsn string) (driver.Conn, error) {
	c, err := d.Driver.Open(dsn)
	if err != nil {
		return nil, err
	}
	return conn{c}, nil
}

/*
OpenConnector lets database/sql open connections with the caller's context.

Without it, database/sql calls Open(dsn), and gosnowflake logs in under a
background context with its own five-minute login retry. An account the server
cannot reach then held the Test button, which allows five seconds, for as long
as the browser would wait, and a report for as long as its statement timeout
did not apply. Through a connector the login is bounded by the query's deadline.
*/
func (d Lowered) OpenConnector(dsn string) (driver.Connector, error) {
	dc, ok := d.Driver.(driver.DriverContext)
	if !ok {
		return dsnConnector{dsn: dsn, d: d}, nil
	}
	c, err := dc.OpenConnector(dsn)
	if err != nil {
		return nil, err
	}
	return connector{inner: c, d: d}, nil
}

type connector struct {
	inner driver.Connector
	d     Lowered
}

func (c connector) Connect(ctx context.Context) (driver.Conn, error) {
	cn, err := c.inner.Connect(ctx)
	if err != nil {
		return nil, err
	}
	return conn{cn}, nil
}

func (c connector) Driver() driver.Driver { return c.d }

// dsnConnector is a connector for a wrapped driver that has none of its own.
type dsnConnector struct {
	dsn string
	d   Lowered
}

func (c dsnConnector) Connect(context.Context) (driver.Conn, error) { return c.d.Open(c.dsn) }
func (c dsnConnector) Driver() driver.Driver                        { return c.d }

// conn passes everything to the wrapped connection and lowers the columns of
// what it reads.
type conn struct{ driver.Conn }

func (c conn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	q, ok := c.Conn.(driver.QueryerContext)
	if !ok {
		return nil, driver.ErrSkip
	}
	r, err := q.QueryContext(ctx, query, args)
	if err != nil {
		return nil, err
	}
	return rows{r}, nil
}

// Ping reaches the account, for a datasource's Test button.
func (c conn) Ping(ctx context.Context) error {
	if p, ok := c.Conn.(driver.Pinger); ok {
		return p.Ping(ctx)
	}
	return nil
}

// ResetSession keeps a broken connection out of the pool, where the wrapped
// driver can tell.
func (c conn) ResetSession(ctx context.Context) error {
	if r, ok := c.Conn.(driver.SessionResetter); ok {
		return r.ResetSession(ctx)
	}
	return nil
}

// ExecContext is refused: cronos reads, and a source has no business being
// written through it.
func (c conn) ExecContext(context.Context, string, []driver.NamedValue) (driver.Result, error) {
	return nil, errReadOnly
}

var errReadOnly = errors.New("snowflake: cronos only reads")

type rows struct{ driver.Rows }

func (r rows) Columns() []string {
	cols := r.Rows.Columns()
	out := make([]string, len(cols))
	for i, c := range cols {
		out[i] = lowered(c)
	}
	return out
}

// lowered is c in lower case if Snowflake folded it to upper, and as it came
// otherwise.
func lowered(c string) string {
	if c != strings.ToUpper(c) {
		return c
	}
	return strings.ToLower(c)
}
