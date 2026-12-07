// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Rollouts in the SQL store: every server's heartbeat, and the one update in
// progress.

package sql

import (
	"context"
	"encoding/json"
	"time"

	"github.com/gsoultan/cronos/internal/app/update"
)

// updateRollout is the rollout's key in cronos_update_state.
const updateRollout = "rollout"

// forgetAfter drops a server that has not reported in a week: it was
// replaced, not paused, and the console should stop listing it.
const forgetAfter = 7 * 24 * time.Hour

// Heartbeat records that this server is up, on which version, in which state.
func (s *Store) Heartbeat(ctx context.Context, i update.Instance) error {
	_, err := s.db.ExecContext(ctx, s.sql(`
		INSERT INTO cronos_instances (id, host, version, how, started_at, seen_at, state)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (id) DO UPDATE SET host = excluded.host, version = excluded.version,
		  how = excluded.how, started_at = excluded.started_at, seen_at = excluded.seen_at,
		  state = excluded.state`),
		i.ID, i.Host, i.Version, i.How, stampNano(i.Started), stampNano(i.Seen), i.State)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, s.sql(`
		INSERT INTO cronos_instance_details (id, detail) VALUES (?, ?)
		ON CONFLICT (id) DO UPDATE SET detail = excluded.detail`), i.ID, i.Detail)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, s.sql(`
		DELETE FROM cronos_instance_details WHERE id IN
		  (SELECT id FROM cronos_instances WHERE seen_at < ?)`), stampNano(i.Seen.Add(-forgetAfter)))
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, s.sql("DELETE FROM cronos_instances WHERE seen_at < ?"),
		stampNano(i.Seen.Add(-forgetAfter)))
	return err
}

// Instances lists every server that has reported in, oldest first.
func (s *Store) Instances(ctx context.Context) ([]update.Instance, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT i.id, i.host, i.version, i.how, i.started_at, i.seen_at, i.state, COALESCE(d.detail, '')
		FROM cronos_instances i LEFT JOIN cronos_instance_details d ON d.id = i.id
		ORDER BY i.started_at`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []update.Instance
	for rows.Next() {
		var i update.Instance
		var started, seen string
		if err := rows.Scan(&i.ID, &i.Host, &i.Version, &i.How, &started, &seen, &i.State, &i.Detail); err != nil {
			return nil, err
		}
		i.Started, i.Seen = unstampNano(started), unstampNano(seen)
		out = append(out, i)
	}
	return out, rows.Err()
}

// Rollout reads the last rollout and its revision.
func (s *Store) Rollout(ctx context.Context) (update.Rollout, int64, bool, error) {
	var r update.Rollout
	ok, rev, err := s.updateState(ctx, updateRollout, &r)
	return r, rev, ok, err
}

/*
SaveRollout writes the rollout only if nobody else has since rev.

Every server ticks the same rollout; this is what keeps two of them from both
taking one turn, or one marking a step done over another halting the lot.
*/
func (s *Store) SaveRollout(ctx context.Context, r update.Rollout, rev int64) (bool, error) {
	body, err := json.Marshal(r)
	if err != nil {
		return false, err
	}
	now := stamp(time.Now())
	q, args := `
		UPDATE cronos_update_state SET body = ?, revision = revision + 1, updated_at = ?, updated_by = ?
		WHERE key = ? AND revision = ?`, []any{string(body), now, r.By, updateRollout, rev}
	if rev == 0 {
		q, args = `
		INSERT INTO cronos_update_state (key, body, revision, updated_at, updated_by)
		VALUES (?, ?, 1, ?, ?) ON CONFLICT (key) DO NOTHING`, []any{updateRollout, string(body), now, r.By}
	}
	res, err := s.db.ExecContext(ctx, s.sql(q), args...)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}
