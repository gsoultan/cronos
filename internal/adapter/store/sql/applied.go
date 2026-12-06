// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Keeping the fixes that were made, and reading them back.

package sql

import (
	"context"
	"encoding/json"
	"time"

	"github.com/gsoultan/cronos/internal/core/advice"
)

// SaveApplied replaces what is kept for the fix.
func (s *Store) SaveApplied(ctx context.Context, a advice.Applied) error {
	body, err := json.Marshal(a)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, s.sql(`INSERT INTO cronos_applied_fixes (org, id, applied_at, body)
		VALUES (?, ?, ?, ?)
		ON CONFLICT (org, id) DO UPDATE SET applied_at = excluded.applied_at, body = excluded.body`),
		a.Org, a.ID, stamp(a.At), string(body))
	return err
}

// Applied reads an organization's fixes made since a time, newest first.
func (s *Store) Applied(ctx context.Context, org string, since time.Time) ([]advice.Applied, error) {
	rows, err := s.db.QueryContext(ctx, s.sql(`SELECT body FROM cronos_applied_fixes
		WHERE org = ? AND applied_at >= ? ORDER BY applied_at DESC`), org, stamp(since))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []advice.Applied
	for rows.Next() {
		var body string
		if err := rows.Scan(&body); err != nil {
			return nil, err
		}
		var a advice.Applied
		if err := json.Unmarshal([]byte(body), &a); err != nil {
			return nil, err
		}
		a.Org = org
		out = append(out, a)
	}
	return out, rows.Err()
}

// PruneApplied removes fixes made before a time.
func (s *Store) PruneApplied(ctx context.Context, before time.Time) (int64, error) {
	res, err := s.db.ExecContext(ctx, s.sql("DELETE FROM cronos_applied_fixes WHERE applied_at < ?"), stamp(before))
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
