// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for rewrite.go.

package sql_test

import (
	"bytes"
	"context"
	"testing"

	store "github.com/gsoultan/cronos/internal/adapter/store/sql"
)

/*
A rewrite changes the bodies it is asked to, keeps every version id, and leaves
the current row alone — on both drivers, because it is a comparison of a
bytes column in a WHERE, and Postgres compares bytea as SQLite does not have to.
*/
func TestRewritingHistoryKeepsTheVersions(t *testing.T) {
	both(t, func(t *testing.T, s *store.Store) {
		ctx := context.Background()
		pr := who("acme", "finance")
		for _, b := range []string{"dsn: a:one@db", "dsn: a:two@db"} {
			if _, err := s.Put(ctx, pr, "DataSource", "wh", []byte(b)); err != nil {
				t.Fatal(err)
			}
		}
		before, _ := s.Versions(ctx, pr, "DataSource", "wh")
		n, err := s.RewriteVersions(ctx, pr, "DataSource", "wh", func(raw []byte) ([]byte, error) {
			return bytes.Replace(raw, []byte("one"), []byte("${secret:x}"), 1), nil
		})
		if err != nil || n != 1 {
			t.Fatalf("rewrote %d, %v", n, err)
		}
		after, _ := s.Versions(ctx, pr, "DataSource", "wh")
		if len(after) != len(before) {
			t.Fatalf("versions %v became %v", before, after)
		}
		for _, v := range after {
			body, _ := s.AtVersion(ctx, pr, "DataSource", "wh", v)
			if bytes.Contains(body, []byte("one")) {
				t.Errorf("%s still holds it: %s", v, body)
			}
		}
		// Another tenant's history is not reachable.
		if n, _ := s.RewriteVersions(ctx, who("other", "p"), "DataSource", "wh",
			func([]byte) ([]byte, error) { return []byte("x"), nil }); n != 0 {
			t.Errorf("rewrote %d of another tenant's versions", n)
		}
	})
}
