// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// The driver, its connector, and a connection that only reads.

package bigquery

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"regexp"
	"sync"
	"time"

	"cloud.google.com/go/bigquery"
	"cloud.google.com/go/civil"
	"google.golang.org/api/option"
)

// Name is what a BigQuery source is opened with.
const Name = "cronos-bigquery"

func init() { sql.Register(Name, Driver{}) }

// Driver opens BigQuery sources.
type Driver struct{}

// Open is OpenConnector for callers that do not use connectors.
func (d Driver) Open(dsn string) (driver.Conn, error) {
	c, err := d.OpenConnector(dsn)
	if err != nil {
		return nil, err
	}
	return c.Connect(context.Background())
}

// OpenConnector reads the DSN. Nothing is reached until the first query.
func (Driver) OpenConnector(dsn string) (driver.Connector, error) {
	c, err := parse(dsn)
	if err != nil {
		return nil, err
	}
	return &connector{cfg: c}, nil
}

/*
connector holds one client for the whole pool.

A BigQuery client is an HTTP client and a token source, safe for concurrent
use, and each "connection" database/sql pools is only a handle on it. Made on
the first connection rather than when the DSN is read, because sql.Open is not
meant to fail for a warehouse being unreachable.
*/
type connector struct {
	cfg    config
	once   sync.Once
	client *bigquery.Client
	err    error
}

func (c *connector) Connect(ctx context.Context) (driver.Conn, error) {
	c.once.Do(func() {
		var opts []option.ClientOption
		if c.cfg.key != nil {
			opts = append(opts, option.WithAuthCredentialsJSON(option.ServiceAccount, c.cfg.key))
		}
		c.client, c.err = bigquery.NewClient(context.WithoutCancel(ctx), c.cfg.project, opts...)
	})
	if c.err != nil {
		return nil, c.err
	}
	return &conn{client: c.client, cfg: c.cfg}, nil
}

func (c *connector) Driver() driver.Driver { return Driver{} }

// Close closes the client, when database/sql closes the pool.
func (c *connector) Close() error {
	if c.client != nil {
		return c.client.Close()
	}
	return nil
}

// conn runs queries. It cannot write, begin a transaction or prepare.
type conn struct {
	client *bigquery.Client
	cfg    config
}

var errReadOnly = errors.New("bigquery: cronos only reads")

func (*conn) Prepare(string) (driver.Stmt, error) { return nil, errReadOnly }
func (*conn) Close() error                        { return nil }
func (*conn) Begin() (driver.Tx, error)           { return nil, errReadOnly }

// CheckNamedValue keeps a value as it is, so a date can still be told from a
// string when the query is built.
func (*conn) CheckNamedValue(*driver.NamedValue) error { return nil }

func (c *conn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	q := c.client.Query(query)
	q.DefaultProjectID, q.DefaultDatasetID = c.cfg.project, c.cfg.dataset
	q.Location, q.MaxBytesBilled = c.cfg.location, c.cfg.maxBytes
	for _, a := range args {
		q.Parameters = append(q.Parameters, bigquery.QueryParameter{Value: param(a.Value)})
	}
	it, err := q.Read(ctx)
	if err != nil {
		return nil, err
	}
	return newRows(it)
}

// Ping runs the smallest query there is, for a datasource's Test button.
func (c *conn) Ping(ctx context.Context) error {
	r, err := c.QueryContext(ctx, "SELECT 1", nil)
	if err != nil {
		return err
	}
	return r.Close()
}

var isoDate = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

// param is a value as a query parameter. A date written as one is a DATE.
func param(v any) any {
	switch x := v.(type) {
	case string:
		if isoDate.MatchString(x) {
			if d, err := civil.ParseDate(x); err == nil {
				return d
			}
		}
	case time.Time:
		return x.UTC()
	case int:
		return int64(x)
	}
	return v
}
