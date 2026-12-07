// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Worker jobs in the SQL store: queries waiting for a worker, and answers
// waiting for the request that asked.

package sql

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/gsoultan/cronos/internal/core/worker"
)

// Job states.
const (
	jobQueued = "queued"
	jobTaken  = "taken"
	jobDone   = "done"
)

// QueueJob leaves a job for a worker.
func (s *Store) QueueJob(ctx context.Context, workerID string, job worker.Job, at time.Time) error {
	body, err := json.Marshal(job)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, s.sql(`
		INSERT INTO cronos_worker_jobs (id, worker_id, state, body, created_at) VALUES (?, ?, ?, ?, ?)`),
		job.ID, workerID, jobQueued, string(body), stamp(at))
	return err
}

/*
TakeJobs hands a worker the jobs queued for it, each to one taker.

Two pollers of the same worker — a restart overlapping the process it replaces
— must not both run a statement against somebody's warehouse, so a job is
claimed by an update that only succeeds while it is still queued.
*/
func (s *Store) TakeJobs(ctx context.Context, workerID string, most int) ([]worker.Job, error) {
	rows, err := s.db.QueryContext(ctx, s.sql(`
		SELECT id, body FROM cronos_worker_jobs WHERE worker_id = ? AND state = ?
		ORDER BY created_at LIMIT ?`), workerID, jobQueued, most)
	if err != nil {
		return nil, err
	}
	var queued []worker.Job
	for rows.Next() {
		var id, body string
		if err := rows.Scan(&id, &body); err != nil {
			rows.Close()
			return nil, err
		}
		var job worker.Job
		if json.Unmarshal([]byte(body), &job) == nil {
			queued = append(queued, job)
		}
	}
	rows.Close()
	var taken []worker.Job
	for _, job := range queued {
		res, err := s.db.ExecContext(ctx, s.sql(
			"UPDATE cronos_worker_jobs SET state = ? WHERE id = ? AND state = ?"), jobTaken, job.ID, jobQueued)
		if affected(res, err, worker.ErrNotFound) == nil {
			taken = append(taken, job)
		}
	}
	return taken, nil
}

// FinishJob records a job's answer, from the worker it was queued for only.
func (s *Store) FinishJob(ctx context.Context, workerID, id string, answer worker.Answer) error {
	body, err := json.Marshal(answer)
	if err != nil {
		return err
	}
	res, err := s.db.ExecContext(ctx, s.sql(`
		UPDATE cronos_worker_jobs SET state = ?, answer = ? WHERE id = ? AND worker_id = ? AND state = ?`),
		jobDone, string(body), id, workerID, jobTaken)
	return affected(res, err, worker.ErrNotFound)
}

// JobAnswer is a job's answer, and whether there is one yet.
func (s *Store) JobAnswer(ctx context.Context, id string) (worker.Answer, bool, error) {
	var answer sql.NullString
	err := s.db.QueryRowContext(ctx, s.sql(
		"SELECT answer FROM cronos_worker_jobs WHERE id = ? AND state = ?"), id, jobDone).Scan(&answer)
	if errors.Is(err, sql.ErrNoRows) {
		return worker.Answer{}, false, nil
	}
	if err != nil {
		return worker.Answer{}, false, err
	}
	var out worker.Answer
	err = json.Unmarshal([]byte(answer.String), &out)
	return out, err == nil, err
}

// DropJob forgets a job, answered or abandoned.
func (s *Store) DropJob(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, s.sql("DELETE FROM cronos_worker_jobs WHERE id = ?"), id)
	return err
}

// SweepJobs drops every job older than before: one whose asker went away.
func (s *Store) SweepJobs(ctx context.Context, before time.Time) error {
	_, err := s.db.ExecContext(ctx, s.sql("DELETE FROM cronos_worker_jobs WHERE created_at < ?"), stamp(before))
	return err
}
