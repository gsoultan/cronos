// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for shared.go's handling of a result too large to keep.

package run

import (
	"context"
	"testing"
	"time"

	"github.com/gsoultan/cronos/internal/core/query"
)

// counted yields n one-column rows, then nothing.
type counted struct {
	n, at int
	ctx   context.Context
}

func (r *counted) Columns() ([]string, error) { return []string{"v"}, nil }
func (r *counted) Next() bool {
	if r.ctx.Err() != nil || r.at >= r.n {
		return false
	}
	r.at++
	return true
}
func (r *counted) Scan(dest ...any) error { *(dest[0].(*any)) = int64(r.at); return nil }
func (r *counted) Err() error             { return r.ctx.Err() }
func (r *counted) Close() error           { return nil }

type manyRows struct {
	n    int
	ctxs chan context.Context
}

func (m manyRows) Execute(ctx context.Context, _ query.Plan) (Rows, error) {
	m.ctxs <- ctx
	return &counted{n: m.n, ctx: ctx}, nil
}

// A result too large to keep is read through to its caller, every row, and
// its query is stopped once that caller closes it rather than left open.
func TestAResultTooLargeToKeepIsReadWholeAndThenStopped(t *testing.T) {
	inner := manyRows{n: sharedRows + 500, ctxs: make(chan context.Context, 2)}
	x := sharingExecutor{inner: inner, c: newShared(), dataset: "d"}
	ctx := withLive(context.Background(), time.Minute)

	rows, err := x.Execute(ctx, query.Plan{})
	if err != nil {
		t.Fatal(err)
	}
	read := 0
	for rows.Next() {
		var v any
		if err := rows.Scan(&v); err != nil {
			t.Fatal(err)
		}
		read++
	}
	if read != inner.n {
		t.Fatalf("read %d rows, want %d", read, inner.n)
	}
	queried := <-inner.ctxs
	if queried.Err() != nil {
		t.Fatal("the query was stopped before its caller was done with it")
	}
	rows.Close()
	if queried.Err() == nil {
		t.Fatal("closing the rows left the query running")
	}
	if len(x.c.entries) != 0 {
		t.Fatal("a result too large to keep was kept")
	}
}
