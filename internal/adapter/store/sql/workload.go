// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Workload stores what report queries cost, by the hour, scoped by organization.

package sql

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/gsoultan/cronos/internal/core/workload"
)

// rollupColumns are cronos_query_rollups' counted columns, in Rollup order.
var rollupColumns = func() []string {
	cols := []string{"runs", "failures", "timeouts", "capped", "row_count", "total_ms"}
	for i := 0; i < workload.NBuckets; i++ {
		cols = append(cols, fmt.Sprintf("b%d", i))
	}
	return cols
}()

const keyColumns = "org, project, source, fingerprint, report, block, origin, hour"

/*
SaveWorkload adds rollups to what is stored under their keys.

An upsert that adds, so two replicas flushing the same hour sum rather than
overwrite each other, and a flush retried after a failure that in fact landed
counts twice rather than losing an hour — the error worth having of the two.
ON CONFLICT … DO UPDATE is spelled the same by Postgres and SQLite, which is
why this is one statement and not two.
*/
func (s *Store) SaveWorkload(ctx context.Context, rollups []workload.Rollup,
	statements []workload.Statement) error {

	return s.inTx(ctx, func(tx *sql.Tx) error {
		up, err := tx.PrepareContext(ctx, s.sql(upsertRollup()))
		if err != nil {
			return err
		}
		defer up.Close()
		for _, r := range rollups {
			if _, err := up.ExecContext(ctx, rollupArgs(r)...); err != nil {
				return err
			}
		}
		return s.saveStatements(ctx, tx, statements)
	})
}

func upsertRollup() string {
	adds := make([]string, 0, len(rollupColumns)+1)
	for _, c := range rollupColumns {
		adds = append(adds, fmt.Sprintf("%s = cronos_query_rollups.%s + excluded.%s", c, c, c))
	}
	adds = append(adds, "max_ms = CASE WHEN excluded.max_ms > cronos_query_rollups.max_ms "+
		"THEN excluded.max_ms ELSE cronos_query_rollups.max_ms END")
	marks := strings.TrimSuffix(strings.Repeat("?, ", 8+len(rollupColumns)+1), ", ")
	return fmt.Sprintf(`INSERT INTO cronos_query_rollups (%s, %s, max_ms) VALUES (%s)
		ON CONFLICT (%s) DO UPDATE SET %s`,
		keyColumns, strings.Join(rollupColumns, ", "), marks, keyColumns, strings.Join(adds, ", "))
}

func rollupArgs(r workload.Rollup) []any {
	args := []any{r.Org, r.Project, r.Source, r.Fingerprint, r.Report, r.Block,
		string(r.Origin), stamp(r.Hour), r.Runs, r.Failures, r.Timeouts, r.Capped, r.Rows, r.TotalMS}
	for _, b := range r.Buckets {
		args = append(args, b)
	}
	return append(args, r.MaxMS)
}

func (s *Store) saveStatements(ctx context.Context, tx *sql.Tx, sts []workload.Statement) error {
	for _, st := range sts {
		_, err := tx.ExecContext(ctx, s.sql(`
			INSERT INTO cronos_query_statements
			  (org, project, source, fingerprint, driver, statement, first_seen, last_seen)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT (org, project, source, fingerprint)
			DO UPDATE SET last_seen = excluded.last_seen, driver = excluded.driver`),
			st.Org, st.Project, st.Source, st.Fingerprint, st.Driver, st.SQL,
			stamp(st.FirstSeen), stamp(st.LastSeen))
		if err != nil {
			return err
		}
	}
	return nil
}

// scoped is the WHERE clause every read starts from: the organization always,
// the projects when the caller may see only some.
func scoped(org string, projects []string) (string, []any) {
	where, args := "org = ?", []any{org}
	if projects != nil {
		if len(projects) == 0 {
			return "1 = 0", nil
		}
		where += " AND project IN (" + strings.TrimSuffix(strings.Repeat("?, ", len(projects)), ", ") + ")"
		for _, p := range projects {
			args = append(args, p)
		}
	}
	return where, args
}
