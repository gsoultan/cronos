// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// relayed is a source the platform cannot reach, answered by the worker that
// can.

package boot

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/gsoultan/cronos/internal/app/fleet"
	"github.com/gsoultan/cronos/internal/app/run"
	"github.com/gsoultan/cronos/internal/core/query"
	"github.com/gsoultan/cronos/internal/core/worker"
)

// relayed asks one worker about one source of one project.
type relayed struct {
	relay   *fleet.Relay
	project func() (string, string)
	source  string
	worker  string
}

// Execute sends the compiled statement to the worker and reads back its rows.
func (r relayed) Execute(ctx context.Context, p query.Plan) (run.Rows, error) {
	if p.Empty() {
		return nil, fmt.Errorf("relay: refusing to send an uncompiled plan")
	}
	args := make([]worker.Cell, len(p.Args()))
	for i, a := range p.Args() {
		args[i] = worker.CellOf(a)
	}
	answer, err := r.ask(ctx, worker.Job{Kind: worker.KindQuery, SQL: p.SQL(), Args: args})
	if err != nil {
		return nil, err
	}
	return newAnswerRows(answer), nil
}

// Probe is the Test button, asked of the worker.
func (r relayed) Probe(ctx context.Context) (time.Duration, error) {
	answer, err := r.ask(ctx, worker.Job{Kind: worker.KindProbe})
	return answer.Took, err
}

func (r relayed) ask(ctx context.Context, job worker.Job) (worker.Answer, error) {
	job.Org, job.Project = r.project()
	job.Source = r.source
	answer, err := r.relay.Ask(ctx, r.worker, job)
	if err != nil {
		return answer, fmt.Errorf("source %q is reached through worker %q: %w", r.source, r.worker, err)
	}
	if answer.Error != "" {
		// The source's own sentence, already redacted on the worker.
		return answer, errors.New(answer.Error)
	}
	return answer, nil
}
