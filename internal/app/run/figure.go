// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Figure reads one stat of a report as a number, for a schedule's alert.

package run

import (
	"context"
	"fmt"

	"github.com/gsoultan/cronos/internal/core/definition"
	"github.com/gsoultan/cronos/internal/core/principal"
)

// ErrNoStat is a schedule's alert naming a stat its report does not have.
var ErrNoStat = fmt.Errorf("%w: no such stat", ErrNotRenderable)

/*
Figure reads the stat headed `stat` and returns its number and its text.

Only that stat's query runs. An alert is asked every time its schedule comes
round and mostly answers "nothing to send", so it should cost one query and
not the whole report. The stat is looked for in `output` first, because that
is the page the schedule sends, then in the report's other outputs.

A stat with no rows has no number, and that is an error rather than a zero:
"revenue fell below ten thousand" must not fire because a warehouse was down.
*/
func (s *Service) Figure(ctx context.Context, r definition.Report, output, stat string,
	params map[string]any, pr principal.Principal) (float64, string, error) {

	blk, ok := statOf(r, output, stat)
	if !ok {
		return 0, "", fmt.Errorf("%w: report %q has no stat %q", ErrNoStat, r.Name, stat)
	}
	one := r
	one.Outputs = []definition.Output{{Name: "figure", Renderer: definition.Interactive,
		Layout: []definition.Block{blk}}}
	view, err := s.Render(ctx, one, Request{Output: "figure", Params: params}, pr)
	if err != nil {
		return 0, "", err
	}
	if len(view.Blocks) != 1 || view.Blocks[0].figure == nil {
		return 0, "", fmt.Errorf("%w: stat %q of report %q has no number", ErrNotRenderable, stat, r.Name)
	}
	b := view.Blocks[0]
	return *b.figure, b.Value, nil
}

// statOf finds the stat headed `stat`, in the named output before the others.
func statOf(r definition.Report, output, stat string) (definition.Block, bool) {
	outs := make([]definition.Output, 0, len(r.Outputs))
	if o, ok := r.Output(output); ok {
		outs = append(outs, o)
	}
	outs = append(outs, r.Outputs...)
	for _, o := range outs {
		for _, blk := range o.Layout {
			if blk.Kind == definition.StatBlock && blk.Heading() == stat {
				return blk, true
			}
		}
	}
	return definition.Block{}, false
}
