// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for propose.go: a question becomes a block that fits its dataset, or nothing.

package explain_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/gsoultan/cronos/internal/app/explain"
	"github.com/gsoultan/cronos/internal/core/definition"
)

func sales() definition.Dataset {
	return definition.Dataset{Name: "sales", Fields: []definition.Field{
		{Name: "ordered_at", Type: "date", Role: definition.Dimension, Label: "Ordered"},
		{Name: "region", Type: "string", Role: definition.Dimension},
		{Name: "customer_email", Type: "string", Role: definition.Dimension, Hidden: true},
		{Name: "revenue", Type: "decimal", Role: definition.Measure},
	}}
}

func propose(t *testing.T, says string) (definition.Block, *recording, error) {
	t.Helper()
	m := &recording{says: says}
	blk, err := explain.New(m).Propose(context.Background(), sales(), "  How is revenue trending by region?  ")
	return blk, m, err
}

// The model is shown the fields it may use and the question, and never a
// hidden field: hidden is how an author keeps a column out of reach.
func TestAProposalIsAskedWithTheVisibleFieldsOnly(t *testing.T) {
	_, m, _ := propose(t, `{"kind":"stat","title":"Revenue","value":"revenue"}`)
	sent := m.got.Turns[0].Text
	for _, must := range []string{"- ordered_at (date, dimension): Ordered", "- revenue (decimal, measure)",
		"<question>\nHow is revenue trending by region?\n</question>"} {
		if !strings.Contains(sent, must) {
			t.Errorf("prompt is missing %q:\n%s", must, sent)
		}
	}
	if strings.Contains(sent, "customer_email") {
		t.Error("a hidden field was sent to the model")
	}
}

// A chart over a date gets a grain whether or not the model gave one, and a
// series only where the chart can draw one.
func TestAProposedChartFitsItsDataset(t *testing.T) {
	blk, _, err := propose(t, "Here you go:\n```json\n"+
		`{"kind":"chart","title":"Revenue by month","chart":"line","x":"ordered_at","y":"revenue","series":"region"}`+"\n```")
	if err != nil {
		t.Fatal(err)
	}
	if blk.Kind != definition.ChartBlock || blk.Chart != definition.LineChart || blk.X.Grain != "month" ||
		blk.Y.Field != "revenue" || blk.Series.Field != "region" || blk.Title != "Revenue by month" {
		t.Fatalf("block = %+v", blk)
	}
	pie, _, err := propose(t, `{"kind":"chart","title":"Share","chart":"pie","x":"region","y":"revenue","series":"region"}`)
	if err != nil || pie.Series.Field != "" || pie.X.Grain != "" {
		t.Fatalf("pie = %+v, %v", pie, err)
	}
}

// Anything that does not fit is refused rather than handed to the builder to
// break: a field that is not there, a hidden one, a measure on the x axis, a
// chart type outside the list, or an answer that is not JSON.
func TestAProposalThatDoesNotFitIsDeclined(t *testing.T) {
	for _, says := range []string{
		`{"kind":"chart","chart":"line","x":"ordered_at","y":"profit"}`,
		`{"kind":"table","columns":["region","customer_email"]}`,
		`{"kind":"chart","chart":"bar","x":"revenue","y":"revenue"}`,
		`{"kind":"chart","chart":"sankey","x":"region","y":"revenue"}`,
		`{"kind":"stat","value":"region"}`,
		`I would draw a line chart.`,
	} {
		if _, _, err := propose(t, says); !errors.Is(err, explain.ErrDeclined) {
			t.Errorf("%s: err = %v, want declined", says, err)
		}
	}
}

// The model saying the data cannot answer is passed on in its words.
func TestAQuestionTheDatasetCannotAnswerSaysWhy(t *testing.T) {
	_, _, err := propose(t, `{"none":"There is no cost field, so margin cannot be worked out."}`)
	if !errors.Is(err, explain.ErrNoChart) || !strings.Contains(err.Error(), "no cost field") {
		t.Fatalf("err = %v", err)
	}
}

func TestAnEmptyQuestionIsRefusedBeforeTheModelIsAsked(t *testing.T) {
	m := &recording{}
	if _, err := explain.New(m).Propose(context.Background(), sales(), "  "); !errors.Is(err, explain.ErrInvalid) {
		t.Fatalf("err = %v", err)
	}
	if len(m.got.Turns) != 0 {
		t.Fatal("the model was asked an empty question")
	}
}
