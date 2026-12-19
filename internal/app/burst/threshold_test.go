// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for threshold.go: a schedule with `when` sends only past its line.

package burst_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/gsoultan/cronos/internal/app/burst"
	"github.com/gsoultan/cronos/internal/core/definition"
	"github.com/gsoultan/cronos/internal/core/history"
)

// finished keeps the status each run closed with.
type finished struct{ status []history.Status }

func (f *finished) Begin(context.Context, history.Run) error          { return nil }
func (f *finished) Delivered(context.Context, history.Delivery) error { return nil }
func (f *finished) Finish(_ context.Context, _ string, r history.Run) error {
	f.status = append(f.status, r.Status)
	return nil
}

// alerting is the statement schedule for one customer, as an alert on its
// "Total billed" stat. c-1 was billed 3,700.50 since January.
func alerting(t *testing.T, sched definition.Schedule, below float64) definition.Schedule {
	t.Helper()
	sched.Burst = nil
	sched.Params = map[string]any{"from": "2026-01-01", "customer_id": "c-1"}
	sched.When = &definition.Threshold{Stat: "Total billed", Below: &below}
	sched.Deliver = []definition.DeliverSpec{{Via: "file", To: "alerts",
		Attach: definition.AttachSpec{Filename: "billed-{{ .run.crossed }}-{{ .run.threshold }}.pdf"}}}
	if err := sched.Validate(); err != nil {
		t.Fatal(err)
	}
	return sched
}

// Under the line, it sends, and says which line in what it sends.
func TestAnAlertSendsOnceItsStatCrossesTheLine(t *testing.T) {
	svc, sched, out, runner := setupRunner(t)
	rec := &finished{}
	svc = svc.WithFigures(runner).WithHistory(rec)

	result, err := svc.Run(context.Background(), alerting(t, sched, 5000), burst.Run{"period": "2026-07"}, owner(""))
	if err != nil {
		t.Fatalf("alert: %v", err)
	}
	if result.Quiet || result.Delivered != 1 {
		t.Fatalf("result = %+v, want one delivery", result)
	}
	if _, err := os.Stat(filepath.Join(out, "alerts", "billed-below-5000.pdf")); err != nil {
		t.Fatalf("the alert was not delivered with its line in the name: %v", err)
	}
	if len(rec.status) != 1 || rec.status[0] != history.Delivered {
		t.Fatalf("recorded %v, want delivered", rec.status)
	}
}

// Inside the line, it sends nothing, renders nothing, and is recorded quiet
// rather than failed or missing.
func TestAnAlertInsideItsLineSendsNothing(t *testing.T) {
	svc, sched, out, runner := setupRunner(t)
	rec, stages := &finished{}, &recorded{}
	svc = svc.WithFigures(runner).WithHistory(rec).WithStages(stages)

	result, err := svc.Run(context.Background(), alerting(t, sched, 1000), burst.Run{"period": "2026-07"}, owner(""))
	if err != nil {
		t.Fatalf("alert: %v", err)
	}
	if !result.Quiet || result.Delivered != 0 {
		t.Fatalf("result = %+v, want quiet", result)
	}
	if entries, _ := os.ReadDir(out); len(entries) != 0 {
		t.Fatalf("a quiet alert delivered %d things", len(entries))
	}
	if stages.count("render") != 0 {
		t.Fatal("a quiet alert typeset a document nobody receives")
	}
	if len(rec.status) != 1 || rec.status[0] != history.Quiet {
		t.Fatalf("recorded %v, want quiet", rec.status)
	}
}

// A stat the report does not have fails the run, by name, rather than
// staying quiet forever about a typo.
func TestAnAlertOnAStatThatIsNotThereFails(t *testing.T) {
	svc, sched, _, runner := setupRunner(t)
	sched = alerting(t, sched, 1000)
	sched.When.Stat = "Total biled"

	_, err := svc.WithFigures(runner).Run(context.Background(), sched, burst.Run{}, owner(""))
	if err == nil {
		t.Fatal("an alert on a stat that does not exist ran")
	}
}

// Without anything to read stats, a `when` fails rather than sending always.
func TestAnAlertWithNothingToReadItFails(t *testing.T) {
	svc, sched, _ := setup(t)
	_, err := svc.Run(context.Background(), alerting(t, sched, 1000), burst.Run{}, owner(""))
	if !errors.Is(err, burst.ErrNoFigures) {
		t.Fatalf("err = %v, want ErrNoFigures", err)
	}
}
