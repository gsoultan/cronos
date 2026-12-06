// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Timed wraps an executor so every query it runs is measured.

package workload

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/gsoultan/cronos/internal/app/run"
	"github.com/gsoultan/cronos/internal/core/query"
	"github.com/gsoultan/cronos/internal/core/workload"
)

// Where says which organization and project a runtime answers for now. A
// function, because a first run can rename the tenant while it serves.
type Where func() (org, project string)

/*
Timed wraps an executor so every query it runs is measured.

A decorator, the same shape as the RLS and audit wrappers: nothing that runs a
query can do it without being timed, because the executor it is handed is
this one.
*/
type Timed struct {
	inner  run.Executor
	sink   Sink
	where  Where
	source string
	driver string
	now    func() time.Time
	// in reads the plans inner runs, when inner is an executor over a
	// database Cronos can read plans from. Nil otherwise.
	in Inspector
}

// Wrap times inner, sending each query's sample to sink. The result still
// verifies if inner did, so publishing's prepare check keeps working.
func Wrap(inner run.Executor, sink Sink, where Where, source, driver string) run.Executor {
	t := &Timed{inner: inner, sink: sink, where: where, source: source, driver: driver, now: time.Now}
	t.in, _ = inner.(Inspector)
	if v, ok := inner.(verifier); ok {
		return &verifying{Timed: t, v: v}
	}
	return t
}

// Execute runs p and measures it. The sample is sent when the rows are closed,
// so the time recorded includes reading them.
func (t *Timed) Execute(ctx context.Context, p query.Plan) (run.Rows, error) {
	started := t.now()
	rows, err := t.inner.Execute(ctx, p)
	org, project := t.where()
	s := workload.Sample{
		Org: org, Project: project, Source: t.source, Driver: t.driver,
		Statement: workload.Normalize(p.SQL()), Labels: workload.From(ctx), Started: started,
	}
	if err != nil {
		s.Took = t.now().Sub(started)
		s.Failed, s.TimedOut = true, timedOut(err)
		t.report(s, p)
		return nil, err
	}
	return &counted{Rows: rows, sample: s, plan: p, timed: t}, nil
}

// report records s, and offers it with its plan to a sink that watches for
// slow statements, when there is a way to read that plan.
func (t *Timed) report(s workload.Sample, p query.Plan) {
	t.sink.Record(s)
	if w, ok := t.sink.(Watcher); ok && t.in != nil {
		w.Offer(s, p, t.in)
	}
}

// timedOut recognises a statement timeout across drivers, which do not agree
// on whether to wrap the context's error or to describe it.
func timedOut(err error) bool {
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "deadline exceeded") ||
		strings.Contains(msg, "statement timeout") ||
		strings.Contains(msg, "timeout_exceeded") ||
		strings.Contains(msg, "max_execution_time")
}

type verifier interface {
	Verify(ctx context.Context, p query.Plan) error
}

// verifying is a Timed over an executor that can also verify. Verifying is
// not timed: it prepares a statement and runs nothing.
type verifying struct {
	*Timed
	v verifier
}

func (v *verifying) Verify(ctx context.Context, p query.Plan) error {
	return v.v.Verify(ctx, p)
}
