// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// A schedule with `when` sends only once its stat has crossed a line.

package burst

import (
	"context"
	"errors"
	"strconv"

	"github.com/gsoultan/cronos/internal/core/definition"
	"github.com/gsoultan/cronos/internal/core/history"
	"github.com/gsoultan/cronos/internal/core/principal"
)

// ErrNoFigures is a schedule with `when` on a service that cannot read stats.
var ErrNoFigures = errors.New("schedule has a when, but nothing here reads a stat")

// Figures reads one stat of a report as a number, and as the reader sees it.
type Figures interface {
	Figure(ctx context.Context, r definition.Report, output, stat string,
		params map[string]any, pr principal.Principal) (float64, string, error)
}

// WithFigures lets a schedule send only when a stat crosses a line.
func (b *Service) WithFigures(f Figures) *Service { b.figures = f; return b }

/*
crossed says whether this run should send, and fills in what it saw.

Asked before any recipient is rendered, and only on a fresh run: a resume
finishes a run that already decided to send, and asking again could stop it
halfway because the number moved in the meantime.

What it saw goes into the run's values, so a subject can say
"Revenue is {{ .run.figure }}, below {{ .run.threshold }}".
*/
func (b *Service) crossed(ctx context.Context, s definition.Schedule, report definition.Report,
	run Run, pr principal.Principal, done map[string]bool) (bool, error) {

	if s.When == nil || len(done) > 0 {
		return true, nil
	}
	if b.figures == nil {
		return false, ErrNoFigures
	}
	params, err := b.bind(s, Row{}, run)
	if err != nil {
		return false, err
	}
	n, said, err := b.figures.Figure(ctx, report, s.Output, s.When.Stat, params, pr)
	if err != nil {
		return false, err
	}
	side, line, ok := s.When.Crossed(n)
	if !ok {
		b.log.Debug("schedule quiet: stat inside its lines",
			"schedule", s.Name, "stat", s.When.Stat, "value", n)
		return false, nil
	}
	run["figure"], run["crossed"] = said, side
	run["threshold"] = strconv.FormatFloat(line, 'f', -1, 64)
	return true, nil
}

// quiet closes a run that had nothing to send.
func (b *Service) quiet(ctx context.Context, r history.Run) Result {
	at := b.now()
	r.FinishedAt, r.Status = &at, history.Quiet
	if err := b.history.Finish(ctx, r.ID, r); err != nil {
		b.log.Error("run not recorded", "run", r.ID, "err", err)
	}
	return Result{ID: r.ID, Quiet: true}
}
