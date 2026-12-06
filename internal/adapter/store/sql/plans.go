// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Keeping the latest plan read for each statement, and reading it back.

package sql

import (
	"context"
	"encoding/json"
	"time"

	"github.com/gsoultan/cronos/internal/core/workload"
)

// SavePlan replaces the inspection kept for its statement.
func (s *Store) SavePlan(ctx context.Context, in workload.Inspection) error {
	body, err := json.Marshal(in)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, s.sql(`INSERT INTO cronos_query_plans
		(org, project, source, fingerprint, read_at, body) VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT (org, project, source, fingerprint)
		DO UPDATE SET read_at = excluded.read_at, body = excluded.body`),
		in.Org, in.Project, in.Source, in.Fingerprint, stamp(in.ReadAt), string(body))
	return err
}

// Plans reads the inspections of one fingerprint in an organization, newest
// first. Projects narrows it; nil means every project.
func (s *Store) Plans(ctx context.Context, org string, projects []string,
	fingerprint string) ([]workload.Inspection, error) {

	where, args := scoped(org, projects)
	return s.readPlans(ctx, `SELECT org, body FROM cronos_query_plans
		WHERE `+where+` AND fingerprint = ? ORDER BY read_at DESC`, append(args, fingerprint)...)
}

// OrgPlans reads every inspection in an organization, newest first.
func (s *Store) OrgPlans(ctx context.Context, org string, projects []string) ([]workload.Inspection, error) {
	where, args := scoped(org, projects)
	return s.readPlans(ctx, `SELECT org, body FROM cronos_query_plans WHERE `+where+` ORDER BY read_at DESC`, args...)
}

func (s *Store) readPlans(ctx context.Context, query string, args ...any) ([]workload.Inspection, error) {
	rows, err := s.db.QueryContext(ctx, s.sql(query), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []workload.Inspection
	for rows.Next() {
		var org, body string
		if err := rows.Scan(&org, &body); err != nil {
			return nil, err
		}
		var in workload.Inspection
		if err := json.Unmarshal([]byte(body), &in); err != nil {
			return nil, err
		}
		in.Org = org
		out = append(out, in)
	}
	return out, rows.Err()
}

// PrunePlans removes inspections read before a time.
func (s *Store) PrunePlans(ctx context.Context, before time.Time) (int64, error) {
	res, err := s.db.ExecContext(ctx, s.sql("DELETE FROM cronos_query_plans WHERE read_at < ?"), stamp(before))
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
