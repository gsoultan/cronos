// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Compare renders a report on both sources and says whether they agree.

package move

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/gsoultan/cronos/internal/app/run"
	"github.com/gsoultan/cronos/internal/core/definition"
	"github.com/gsoultan/cronos/internal/core/principal"
)

/*
Compare renders report as it reads now and as it would read after the move,
and compares what each block draws.

What a person sees is the claim a move makes, so that is what is compared:
the numbers, labels and order of every block, the database having done the
aggregation both times. Numbers agree to nine significant digits, so a sum
two databases add up in a different order is not a difference.
*/
func (s *Service) Compare(ctx context.Context, pr principal.Principal, from, to, report string,
	finals []string) (ReportCheck, error) {
	p, err := s.ends(pr, from, to)
	if err != nil {
		return ReportCheck{}, err
	}
	r, ok := s.report(report)
	if !ok {
		return ReportCheck{}, fmt.Errorf("%w: no report %q", ErrSource, report)
	}
	moved, err := s.translatedAll(p, finals)
	if err != nil {
		return ReportCheck{}, err
	}
	return s.check(ctx, pr, p, r, moved), nil
}

// check renders r both ways.
func (s *Service) check(ctx context.Context, pr principal.Principal, p Plan, r definition.Report,
	moved map[string]definition.Dataset) ReportCheck {
	out := ReportCheck{Report: r.Name, Title: r.Heading(), Blocks: []BlockCheck{}}
	before, err := run.New(s.datasets, s.engines).Render(ctx, r, run.Request{}, pr)
	if err != nil {
		out.Problem = "It does not render on " + p.From + " now: " + err.Error()
		return out
	}
	after, err := run.New(overlay{base: s.datasets, moved: moved}, s.engines).Render(ctx, r, run.Request{}, pr)
	if err != nil {
		out.Problem = "It does not render on " + p.To + ": " + err.Error()
		return out
	}
	for i, b := range before.Blocks {
		var dst string
		if i < len(after.Blocks) {
			dst = canonical(after.Blocks[i])
		}
		out.Blocks = append(out.Blocks, compared(b.Title, canonical(b), dst))
	}
	return out
}

// compared judges one block. A table whose rows are the same in another
// order agrees: its sort ties, and two databases break a tie differently.
func compared(title, src, dst string) BlockCheck {
	c := BlockCheck{Title: title, Same: src == dst}
	if c.Same {
		return c
	}
	a, isTable := unordered(src)
	if b, _ := unordered(dst); isTable && a == b {
		c.Same, c.Note = true, "The same rows; where the table's sort ties, they came back in another order."
		return c
	}
	if isTable {
		c.Note = "Where the table's sort ties, a page can hold different rows on each side. Sort it by more columns, or compare a total."
	}
	c.Source, c.Target = clip(src), clip(dst)
	return c
}

// unordered is a table block's rows, sorted; ok is false for any other kind.
func unordered(block string) (string, bool) {
	var b struct {
		Kind string            `json:"kind"`
		Rows []json.RawMessage `json:"rows"`
	}
	if json.Unmarshal([]byte(block), &b) != nil || b.Kind != "table" {
		return "", false
	}
	rows := make([]string, len(b.Rows))
	for i, r := range b.Rows {
		rows[i] = string(r)
	}
	slices.Sort(rows)
	return strings.Join(rows, "\n"), true
}

func (s *Service) report(name string) (definition.Report, bool) {
	for _, r := range s.catalog.Reports() {
		if r.Name == name {
			return r, true
		}
	}
	return definition.Report{}, false
}

// canonical is a block as JSON with every number to nine significant digits.
func canonical(b run.Block) string {
	raw, err := json.Marshal(b)
	if err != nil {
		return err.Error()
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return err.Error()
	}
	out, _ := json.Marshal(rounded(v))
	return string(out)
}

func rounded(v any) any {
	switch x := v.(type) {
	case json.Number:
		if f, err := x.Float64(); err == nil {
			return json.Number(strconv.FormatFloat(f, 'g', 9, 64))
		}
	case map[string]any:
		for k, e := range x {
			x[k] = rounded(e)
		}
	case []any:
		for i, e := range x {
			x[i] = rounded(e)
		}
	}
	return v
}

// clip keeps what is shown of a differing block short enough to read.
func clip(s string) string {
	if len(s) > 600 {
		return s[:600] + "…"
	}
	return s
}
