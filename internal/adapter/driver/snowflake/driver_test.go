// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for driver.go, against a stand-in for Snowflake's driver.

package snowflake_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"reflect"
	"testing"
	"time"

	"github.com/gsoultan/cronos/internal/adapter/driver/snowflake"
)

// folding answers every query as Snowflake does: unquoted names in upper case,
// a quoted one as written.
type folding struct{}

func (folding) Open(string) (driver.Conn, error) { return foldingConn{}, nil }

type foldingConn struct{}

func (foldingConn) Prepare(string) (driver.Stmt, error) { return nil, driver.ErrSkip }
func (foldingConn) Close() error                        { return nil }
func (foldingConn) Begin() (driver.Tx, error)           { return nil, driver.ErrSkip }
func (foldingConn) QueryContext(context.Context, string, []driver.NamedValue) (driver.Rows, error) {
	return &one{cols: []string{"REGION", "TOTAL", "Revenue"}}, nil
}

type one struct {
	cols []string
	done bool
}

func (o *one) Columns() []string { return o.cols }
func (o *one) Close() error      { return nil }
func (o *one) Next(dest []driver.Value) error {
	if o.done {
		return io.EOF
	}
	o.done = true
	dest[0], dest[1], dest[2] = "EMEA", 12.5, 3.0
	return nil
}

func TestColumnsComeBackInTheCaseTheDatasetWroteThem(t *testing.T) {
	sql.Register("folding-test", snowflake.Lowered{Driver: folding{}})
	db, err := sql.Open("folding-test", "")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	rows, err := db.QueryContext(context.Background(), "SELECT region, total, \"Revenue\" FROM sales")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"region", "total", "Revenue"}; !reflect.DeepEqual(cols, want) {
		t.Fatalf("columns = %v, want %v", cols, want)
	}
	if _, err := db.ExecContext(context.Background(), "DELETE FROM sales"); err == nil {
		t.Fatal("a statement was written through a source")
	}
}

// patient logs in the way gosnowflake does with an unreachable account: it
// keeps trying until the context it was given ends.
type patient struct{ folding }

func (patient) OpenConnector(string) (driver.Connector, error) { return patientConnector{}, nil }

type patientConnector struct{}

func (patientConnector) Connect(ctx context.Context) (driver.Conn, error) {
	<-ctx.Done()
	return nil, ctx.Err()
}
func (patientConnector) Driver() driver.Driver { return patient{} }

// The login is bounded by the caller's deadline. Opened through Open(dsn), it
// ran under a background context and only gosnowflake's own five-minute retry
// ended it.
func (patient) Open(string) (driver.Conn, error) {
	<-make(chan struct{}) // what Open(dsn) amounts to for an unreachable account
	return nil, nil
}

func TestALoginEndsWithTheCallersDeadline(t *testing.T) {
	sql.Register("patient-test", snowflake.Lowered{Driver: patient{}})
	db, err := sql.Open("patient-test", "")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- db.PingContext(ctx) }()
	select {
	case err := <-done:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("err = %v, want the deadline", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the login outlived the caller's deadline")
	}
}
