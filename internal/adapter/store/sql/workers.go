// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Workers in the SQL store: the machines, what each serves, and the hashes of
// their credentials.

package sql

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/gsoultan/cronos/internal/core/worker"
)

// CreateWorker records a new worker and the hash of its enrollment token.
func (s *Store) CreateWorker(ctx context.Context, w worker.Worker, enrollHash string, expires time.Time) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, s.sql(`
			INSERT INTO cronos_workers (id, name, created_at, created_by, enroll_hash, enroll_expires)
			VALUES (?, ?, ?, ?, ?, ?)`),
			w.ID, w.Name, stamp(w.CreatedAt), w.CreatedBy, enrollHash, stamp(expires))
		if err != nil {
			if duplicate(err) {
				return worker.ErrExists
			}
			return err
		}
		return s.writeServes(ctx, tx, w.ID, w.Serves)
	})
}

// Workers lists every worker, by name.
func (s *Store) Workers(ctx context.Context) ([]worker.Worker, error) {
	return s.readWorkers(ctx, "ORDER BY w.name", nil)
}

// Worker reads one.
func (s *Store) Worker(ctx context.Context, id string) (worker.Worker, error) {
	out, err := s.readWorkers(ctx, "WHERE w.id = ?", []any{id})
	if err != nil {
		return worker.Worker{}, err
	}
	if len(out) == 0 {
		return worker.Worker{}, worker.ErrNotFound
	}
	return out[0], nil
}

// ByKey is the worker holding a key.
func (s *Store) ByKey(ctx context.Context, keyHash string) (worker.Worker, error) {
	out, err := s.readWorkers(ctx, "WHERE w.key_hash = ?", []any{keyHash})
	if err != nil {
		return worker.Worker{}, err
	}
	if len(out) == 0 {
		return worker.Worker{}, worker.ErrKey
	}
	return out[0], nil
}

// SetServes replaces what a worker serves.
func (s *Store) SetServes(ctx context.Context, id string, serves []worker.Serve) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if err := s.exists(ctx, tx, id); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, s.sql(
			"DELETE FROM cronos_worker_serves WHERE worker_id = ?"), id); err != nil {
			return err
		}
		return s.writeServes(ctx, tx, id, serves)
	})
}

// SetEnrollment issues a new enrollment token for a worker.
func (s *Store) SetEnrollment(ctx context.Context, id, enrollHash string, expires time.Time) error {
	res, err := s.db.ExecContext(ctx, s.sql(`
		UPDATE cronos_workers SET enroll_hash = ?, enroll_expires = ? WHERE id = ?`),
		enrollHash, stamp(expires), id)
	return affected(res, err, worker.ErrNotFound)
}

/*
Enroll spends a token and records the key it was traded for.

The UPDATE carries the whole check: this token, unexpired. Two machines
presenting the same token at once both pass a SELECT; only one of them gets a
row from this.
*/
func (s *Store) Enroll(ctx context.Context, enrollHash, keyHash string, at time.Time) (worker.Worker, error) {
	var id string
	err := s.db.QueryRowContext(ctx, s.sql(`
		SELECT id FROM cronos_workers WHERE enroll_hash = ? AND enroll_expires > ?`),
		enrollHash, stamp(at)).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return worker.Worker{}, worker.ErrEnrollment
	}
	if err != nil {
		return worker.Worker{}, err
	}
	res, err := s.db.ExecContext(ctx, s.sql(`
		UPDATE cronos_workers SET enroll_hash = NULL, enroll_expires = NULL, key_hash = ?, last_seen = ?
		WHERE id = ? AND enroll_hash = ? AND enroll_expires > ?`),
		keyHash, stamp(at), id, enrollHash, stamp(at))
	if err := affected(res, err, worker.ErrEnrollment); err != nil {
		return worker.Worker{}, err
	}
	return s.Worker(ctx, id)
}

// Seen records a call from the worker.
func (s *Store) Seen(ctx context.Context, id, version string, at time.Time) error {
	res, err := s.db.ExecContext(ctx, s.sql(
		"UPDATE cronos_workers SET last_seen = ?, version = ? WHERE id = ?"), stamp(at), version, id)
	return affected(res, err, worker.ErrNotFound)
}

// DeleteWorker removes a worker and what it serves.
func (s *Store) DeleteWorker(ctx context.Context, id string) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, s.sql(
			"DELETE FROM cronos_worker_serves WHERE worker_id = ?"), id); err != nil {
			return err
		}
		res, err := tx.ExecContext(ctx, s.sql("DELETE FROM cronos_workers WHERE id = ?"), id)
		return affected(res, err, worker.ErrNotFound)
	})
}

func (s *Store) readWorkers(ctx context.Context, where string, args []any) ([]worker.Worker, error) {
	rows, err := s.db.QueryContext(ctx, s.sql(`
		SELECT w.id, w.name, w.created_at, w.created_by, w.key_hash IS NOT NULL, w.last_seen, w.version
		FROM cronos_workers w `+where), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []worker.Worker
	for rows.Next() {
		var w worker.Worker
		var created string
		var seen sql.NullString
		if err := rows.Scan(&w.ID, &w.Name, &created, &w.CreatedBy, &w.Enrolled, &seen, &w.Version); err != nil {
			return nil, err
		}
		w.CreatedAt = unstamp(created)
		if seen.Valid {
			at := unstamp(seen.String)
			w.LastSeen = &at
		}
		out = append(out, w)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, s.attachServes(ctx, out)
}

func (s *Store) attachServes(ctx context.Context, ws []worker.Worker) error {
	for i := range ws {
		rows, err := s.db.QueryContext(ctx, s.sql(`
			SELECT org, project, host FROM cronos_worker_serves
			WHERE worker_id = ? ORDER BY org, project`), ws[i].ID)
		if err != nil {
			return err
		}
		ws[i].Serves = []worker.Serve{}
		for rows.Next() {
			var sv worker.Serve
			if err := rows.Scan(&sv.Org, &sv.Project, &sv.Host); err != nil {
				rows.Close()
				return err
			}
			ws[i].Serves = append(ws[i].Serves, sv)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) writeServes(ctx context.Context, tx *sql.Tx, id string, serves []worker.Serve) error {
	for _, sv := range serves {
		if _, err := tx.ExecContext(ctx, s.sql(`
			INSERT INTO cronos_worker_serves (worker_id, org, project, host) VALUES (?, ?, ?, ?)`),
			id, sv.Org, sv.Project, sv.Host); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) exists(ctx context.Context, tx *sql.Tx, id string) error {
	var one int
	err := tx.QueryRowContext(ctx, s.sql("SELECT 1 FROM cronos_workers WHERE id = ?"), id).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return worker.ErrNotFound
	}
	return err
}

// affected turns "no row changed" into the error a caller expects.
func affected(res sql.Result, err error, none error) error {
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return none
	}
	return nil
}
