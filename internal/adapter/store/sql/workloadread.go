// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Reading an organization's query rollups and statements back, and pruning them.

package sql

import (
	"context"
	"strings"
	"time"

	"github.com/gsoultan/cronos/internal/core/workload"
)

// Rollups reads an organization's rollups since a time.
func (s *Store) Rollups(ctx context.Context, org string, projects []string,
	since time.Time) ([]workload.Rollup, error) {

	where, args := scoped(org, projects)
	rows, err := s.db.QueryContext(ctx, s.sql("SELECT "+keyColumns+", "+
		strings.Join(rollupColumns, ", ")+", max_ms FROM cronos_query_rollups WHERE "+
		where+" AND hour >= ?"), append(args, stamp(since))...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []workload.Rollup
	for rows.Next() {
		var r workload.Rollup
		var origin, hour string
		dest := []any{&r.Org, &r.Project, &r.Source, &r.Fingerprint, &r.Report, &r.Block,
			&origin, &hour, &r.Runs, &r.Failures, &r.Timeouts, &r.Capped, &r.Rows, &r.TotalMS}
		for i := range r.Buckets {
			dest = append(dest, &r.Buckets[i])
		}
		if err := rows.Scan(append(dest, &r.MaxMS)...); err != nil {
			return nil, err
		}
		r.Origin = workload.Origin(origin)
		r.Hour, _ = time.Parse(time.RFC3339, hour)
		out = append(out, r)
	}
	return out, rows.Err()
}

// Statements reads an organization's recorded statements.
func (s *Store) Statements(ctx context.Context, org string,
	projects []string) ([]workload.Statement, error) {

	where, args := scoped(org, projects)
	rows, err := s.db.QueryContext(ctx, s.sql(`SELECT org, project, source, fingerprint,
		driver, statement, first_seen, last_seen FROM cronos_query_statements WHERE `+where), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []workload.Statement
	for rows.Next() {
		var st workload.Statement
		var first, last string
		if err := rows.Scan(&st.Org, &st.Project, &st.Source, &st.Fingerprint,
			&st.Driver, &st.SQL, &first, &last); err != nil {
			return nil, err
		}
		st.FirstSeen, _ = time.Parse(time.RFC3339, first)
		st.LastSeen, _ = time.Parse(time.RFC3339, last)
		out = append(out, st)
	}
	return out, rows.Err()
}

// PruneWorkload removes rollups from before a time, and statements not seen
// since then.
func (s *Store) PruneWorkload(ctx context.Context, before time.Time) (int64, error) {
	res, err := s.db.ExecContext(ctx, s.sql("DELETE FROM cronos_query_rollups WHERE hour < ?"), stamp(before))
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	_, err = s.db.ExecContext(ctx, s.sql("DELETE FROM cronos_query_statements WHERE last_seen < ?"), stamp(before))
	return n, err
}
