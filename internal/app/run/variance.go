// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Variance is a variance chart's row, read from a plan and an actual, and formatted.

package run

import (
	"math"

	"github.com/gsoultan/cronos/internal/core/definition"
)

// Variance is a variance chart's row: a category, the plan it was measured
// from, the actual measured against it, and the gap between them, read along
// XAxis from nothing.
type Variance struct {
	Label  string  `json:"label"`
	Plan   float64 `json:"plan"`
	Actual float64 `json:"actual"`
	Gap    float64 `json:"gap"`
	// Good says the gap is the good kind: over plan where higher is better,
	// under it where lower is.
	Good bool `json:"good"`
	// PlanSaid, ActualSaid and GapSaid are the figures as text, the gap
	// signed; Share is the gap as a share of the plan, signed, and empty
	// where the plan is nothing and a share of it means nothing.
	PlanSaid   string `json:"planSaid"`
	ActualSaid string `json:"actualSaid"`
	GapSaid    string `json:"gapSaid"`
	Share      string `json:"share,omitempty"`
}

// readVariances reads (bucket, plan, actual) into a row each, with the one
// scale every gap is read along: from the largest shortfall to the largest
// excess, through nothing.
func readVariances(blk definition.Block, rows Rows) ([]Variance, []string, *Axis, error) {
	tracks, _, _, err := readCombo(blk, rows)
	if err != nil || len(tracks) != 2 {
		return nil, nil, nil, err
	}
	out := make([]Variance, len(tracks[0].Bars))
	reach := []float64{0}
	for i, plan := range tracks[0].Bars {
		actual := tracks[1].Bars[i]
		gap := actual.Value - plan.Value
		out[i] = Variance{Label: plan.Label, Plan: plan.Value, Actual: actual.Value, Gap: gap,
			Good:     gap == 0 || (gap > 0) != blk.Lower(),
			PlanSaid: plan.Formatted, ActualSaid: actual.Formatted, GapSaid: signed(gap, compact),
			Share: shareOfPlan(gap, plan.Value)}
		reach = append(reach, gap)
	}
	x := spanAxis(reach)
	return out, []string{tracks[0].Label, tracks[1].Label}, &x, nil
}

// shareOfPlan is a gap as a signed share of the plan it is measured from —
// of the plan's size, so a cost line planned at −40 and run at −50 is 25%
// over rather than 25% under. Empty against a plan of nothing.
func shareOfPlan(gap, plan float64) string {
	if plan == 0 {
		return ""
	}
	return signed(gap/math.Abs(plan), percentOf)
}

// writeVariances formats each row's figures and the scale by the actual's
// format, which is the one the plan is measured in too.
func (b *Block) writeVariances(blk definition.Block, ds definition.Dataset) {
	if len(blk.Metrics) != 2 {
		return
	}
	plan, actual := formatOf(ds, blk.Metrics[0].Field), formatOf(ds, blk.Metrics[1].Field)
	for i := range b.Variances {
		v := &b.Variances[i]
		v.PlanSaid, v.ActualSaid = writeOne(plan, v.Plan, v.PlanSaid), writeOne(actual, v.Actual, v.ActualSaid)
		if !actual.plain() {
			v.GapSaid = signed(v.Gap, actual.short)
		}
	}
	writeAxis(b.XAxis, actual)
	for i, m := range blk.Metrics {
		if m.Label == "" && i < len(b.Ends) {
			b.Ends[i] = labelOf(ds, m.Field)
		}
	}
}
