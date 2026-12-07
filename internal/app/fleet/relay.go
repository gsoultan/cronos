// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Relay asks a worker to run a query against a source only it reaches, and
// waits for the answer.

package fleet

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/gsoultan/cronos/internal/core/worker"
)

// ErrOffline means the worker that reaches a source has not checked in
// recently, so asking it would only wait.
var ErrOffline = errors.New("fleet: the worker that reaches this source is offline")

// ErrNoAnswer means the worker took longer than an asker waits.
var ErrNoAnswer = errors.New("fleet: the worker did not answer in time")

const (
	// askFor bounds a relayed query, past the source's own timeout, so a
	// worker that took a job and died does not hold a request forever.
	askFor = 90 * time.Second
	// takeMost is how many jobs one poll hands a worker.
	takeMost = 16
	// jobsKept is how long an abandoned job may sit before it is swept.
	jobsKept = 10 * time.Minute
)

// Relay is the platform's side of a relayed query.
type Relay struct {
	jobs  Jobs
	fleet *Service
	// tick is how often a waiting side looks again.
	tick time.Duration
}

// NewRelay asks the fleet's workers through jobs.
func NewRelay(jobs Jobs, fleet *Service) *Relay {
	return &Relay{jobs: jobs, fleet: fleet, tick: 100 * time.Millisecond}
}

/*
Ask has the named worker run a job, and returns its answer.

Refused at once, rather than queued, when the worker is offline or does not
serve the job's project: a worker that does not serve the project has neither
the source's definition nor its password, and a person pressing Test should be
told which worker to look at, not wait a minute and a half to be told nothing.
*/
func (r *Relay) Ask(ctx context.Context, name string, job worker.Job) (worker.Answer, error) {
	w, err := r.named(ctx, name)
	if err != nil {
		return worker.Answer{}, err
	}
	switch {
	case !w.ServesProject(job.Org, job.Project):
		return worker.Answer{}, fmt.Errorf("%w: worker %q does not serve %s/%s",
			ErrNotServed, name, job.Org, job.Project)
	case !w.IsOnline(r.fleet.now()):
		return worker.Answer{}, fmt.Errorf("%w: worker %q", ErrOffline, name)
	}
	job.ID = worker.NewJobID()
	if err := r.jobs.QueueJob(ctx, w.ID, job, r.fleet.now()); err != nil {
		return worker.Answer{}, err
	}
	defer r.jobs.DropJob(context.WithoutCancel(ctx), job.ID)
	return r.await(ctx, name, job.ID)
}

func (r *Relay) await(ctx context.Context, name, id string) (worker.Answer, error) {
	ctx, cancel := context.WithTimeout(ctx, askFor)
	defer cancel()
	t := time.NewTicker(r.tick)
	defer t.Stop()
	for {
		answer, done, err := r.jobs.JobAnswer(ctx, id)
		if err != nil || done {
			return answer, err
		}
		select {
		case <-ctx.Done():
			return worker.Answer{}, fmt.Errorf("%w: worker %q", ErrNoAnswer, name)
		case <-t.C:
		}
	}
}

func (r *Relay) named(ctx context.Context, name string) (worker.Worker, error) {
	all, err := r.fleet.Workers(ctx)
	if err != nil {
		return worker.Worker{}, err
	}
	for _, w := range all {
		if w.Name == name {
			return w, nil
		}
	}
	return worker.Worker{}, fmt.Errorf("%w: no worker is named %q", worker.ErrNotFound, name)
}

// Take is a worker's long poll: the jobs waiting for it, or none after wait.
func (r *Relay) Take(ctx context.Context, w worker.Worker, wait time.Duration) ([]worker.Job, error) {
	r.jobs.SweepJobs(ctx, r.fleet.now().Add(-jobsKept))
	ctx, cancel := context.WithTimeout(ctx, wait)
	defer cancel()
	t := time.NewTicker(r.tick * 2)
	defer t.Stop()
	for {
		jobs, err := r.jobs.TakeJobs(ctx, w.ID, takeMost)
		if err != nil || len(jobs) > 0 {
			return jobs, err
		}
		select {
		case <-ctx.Done():
			return nil, nil
		case <-t.C:
		}
	}
}

// Finish records a worker's answer to a job it took.
func (r *Relay) Finish(ctx context.Context, w worker.Worker, id string, answer worker.Answer) error {
	return r.jobs.FinishJob(ctx, w.ID, id, answer)
}
