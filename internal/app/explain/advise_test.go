// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests that a recommendation is explained from its checks, never its SQL or projects.

package explain_test

import (
	"context"
	"strings"
	"testing"

	"github.com/gsoultan/cronos/internal/app/explain"
	"github.com/gsoultan/cronos/internal/core/advice"
)

type recording struct {
	got  explain.Prompt
	says string
}

func (r *recording) Complete(_ context.Context, p explain.Prompt) (string, error) {
	r.got = p
	return r.says, nil
}

func TestAdviseSendsTheFindingButNotItsSQLOrProjects(t *testing.T) {
	m := &recording{says: "  Orders is read end to end.  "}
	r := advice.Recommendation{Title: "Index orders on (sku)", Kind: advice.Index, Driver: "postgres",
		Project: "finance-secret", Statements: []string{"fp"}, Reports: []string{"sales"},
		Projects: []advice.Share{{Project: "finance-secret"}},
		Evidence: []advice.Check{{Name: "Full scan", Passed: true, Detail: "400,000 rows read for 12 kept."}},
		Fix:      advice.Fix{SQL: "CREATE INDEX CONCURRENTLY ix ON orders (sku)", Notes: []string{"Builds without blocking writes."}},
		Saving:   advice.Saving{RunsPerWeek: 500, P95MS: 1500, PredictedMS: 40, MSPerWeek: 730000, Estimated: true}}
	a, err := explain.New(m).Advise(context.Background(), r)
	if err != nil || a.Text != "Orders is read end to end." {
		t.Fatalf("%v %q", err, a.Text)
	}
	sent := m.got.Turns[0].Text
	for _, must := range []string{"Full scan (found): 400,000 rows read", "Builds without blocking writes", "p95): 1500 ms"} {
		if !strings.Contains(sent, must) {
			t.Errorf("the finding lacks %q:\n%s", must, sent)
		}
	}
	for _, never := range []string{"CREATE INDEX", "finance-secret"} {
		if strings.Contains(sent, never) {
			t.Errorf("%q reached the model", never)
		}
	}
	if !strings.Contains(m.got.System, "Never write SQL") {
		t.Error("the instruction does not forbid SQL")
	}
}
