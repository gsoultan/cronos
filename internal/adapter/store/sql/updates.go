// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Updates in the SQL store: the policy, the last check and the history.

package sql

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/gsoultan/cronos/internal/app/update"
	"github.com/gsoultan/cronos/internal/core/release"
)

// Keys in cronos_update_state.
const (
	updatePolicy = "policy"
	updateCheck  = "check"
)

/*
None of this is scoped by organisation or project, and it is the only kind of
thing in this store that should not be: there is one version of cronos running
per deployment. Reached only through /v1/platform, behind CanAdminPlatform,
like the rest of platform.go.
*/

// UpdatePolicy reads the Owner's choice; false when nobody has made one.
func (s *Store) UpdatePolicy(ctx context.Context) (release.Policy, bool, error) {
	var p release.Policy
	ok, _, err := s.updateState(ctx, updatePolicy, &p)
	return p, ok, err
}

// SetUpdatePolicy records it.
func (s *Store) SetUpdatePolicy(ctx context.Context, p release.Policy, by string) error {
	return s.putUpdateState(ctx, updatePolicy, p, by)
}

// LastCheck reads what the last look at the feed found.
func (s *Store) LastCheck(ctx context.Context) (update.Check, bool, error) {
	var c update.Check
	ok, _, err := s.updateState(ctx, updateCheck, &c)
	return c, ok, err
}

// SaveCheck records it.
func (s *Store) SaveCheck(ctx context.Context, c update.Check) error {
	return s.putUpdateState(ctx, updateCheck, c, "cronos")
}

// RecordUpdate appends one event to the history.
func (s *Store) RecordUpdate(ctx context.Context, e update.Event) error {
	_, err := s.db.ExecContext(ctx, s.sql(`
		INSERT INTO cronos_update_events (id, at, from_version, to_version, outcome, by_whom, detail)
		VALUES (?, ?, ?, ?, ?, ?, ?)`),
		e.ID, stampNano(e.At), e.From, e.To, e.Outcome, e.By, e.Detail)
	return err
}

// UpdateHistory is the newest events first, checks left out: a line a day
// saying "nothing new" would bury the three lines that matter.
func (s *Store) UpdateHistory(ctx context.Context, limit int) ([]update.Event, error) {
	rows, err := s.db.QueryContext(ctx, s.sql(`
		SELECT id, at, from_version, to_version, outcome, by_whom, detail
		FROM cronos_update_events WHERE outcome <> ?
		ORDER BY at DESC LIMIT ?`), update.Checked, limit)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := []update.Event{}
	for rows.Next() {
		var e update.Event
		var at string
		if err := rows.Scan(&e.ID, &at, &e.From, &e.To, &e.Outcome, &e.By, &e.Detail); err != nil {
			return nil, err
		}
		e.At = unstampNano(at)
		out = append(out, e)
	}
	return out, rows.Err()
}

// updateState reads one document and its revision.
func (s *Store) updateState(ctx context.Context, key string, into any) (bool, int64, error) {
	var body string
	var rev int64
	err := s.db.QueryRowContext(ctx, s.sql(
		"SELECT body, revision FROM cronos_update_state WHERE key = ?"), key).Scan(&body, &rev)
	if errors.Is(err, sql.ErrNoRows) {
		return false, 0, nil
	}
	if err != nil {
		return false, 0, err
	}
	return true, rev, json.Unmarshal([]byte(body), into)
}

// putUpdateState writes one document, whatever revision it was at.
func (s *Store) putUpdateState(ctx context.Context, key string, v any, by string) error {
	body, err := json.Marshal(v)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, s.sql(`
		INSERT INTO cronos_update_state (key, body, revision, updated_at, updated_by)
		VALUES (?, ?, 1, ?, ?)
		ON CONFLICT (key) DO UPDATE SET body = excluded.body,
		  revision = cronos_update_state.revision + 1,
		  updated_at = excluded.updated_at, updated_by = excluded.updated_by`),
		key, string(body), stamp(time.Now()), by)
	return err
}
