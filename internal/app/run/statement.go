// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Statement renders one recipient's document.

package run

import (
	"bytes"
	"context"
	"fmt"
	"regexp"

	"github.com/gsoultan/cronos/internal/app/burst"
	"github.com/gsoultan/cronos/internal/core/definition"
	"github.com/gsoultan/cronos/internal/core/document"
	"github.com/gsoultan/cronos/internal/core/principal"
	"github.com/gsoultan/cronos/internal/core/workload"
)

// Statements turns a report's paginated output into a rendered document.
//
// It sits between run and the typesetter because the mapping is a reporting
// decision rather than a typesetting one: which block becomes the table, which
// columns it carries, what the group is called. The renderer only draws.
type Statements struct {
	svc       *Service
	renderer  burst.Renderer
	workbooks Workbooks
	templates Templates
}

// NewStatements wires the bridge.
func NewStatements(s *Service, r burst.Renderer) *Statements {
	return &Statements{svc: s, renderer: r}
}

// WithWorkbooks adds spreadsheet output.
func (s *Statements) WithWorkbooks(w Workbooks) *Statements { s.workbooks = w; return s }

// WithTemplates lets a header or footer draw with a Template definition.
func (s *Statements) WithTemplates(t Templates) *Statements { s.templates = t; return s }

// Statement renders one recipient's document.
//
// The recipient is already decided: params carry their id, and the dataset's
// row scope carries the rest. This produces a document with exactly one group,
// which is what makes "Page 1 of 2" mean the recipient's own statement rather
// than the run's — see internal/adapter/render/paginated.
func (s *Statements) Statement(ctx context.Context, r definition.Report, output string,
	params map[string]any, pr principal.Principal) (burst.StatementResult, error) {

	ctx = workload.WithReport(ctx, r.Name)
	out, ok := r.Output(output)
	if !ok {
		return burst.StatementResult{}, fmt.Errorf("%w: report %q has no output %q",
			ErrNotRenderable, r.Name, output)
	}
	if out.Renderer == definition.Spreadsheet && s.workbooks != nil {
		// A workbook is a document too, as far as anybody sending one is
		// concerned. Refusing it here refused every Excel output the share
		// panel offered and every schedule that named one, while the writer
		// below sat unused.
		book, err := s.Spreadsheet(ctx, r, output, params, pr)
		return burst.StatementResult{Document: book}, err
	}
	if out.Renderer != definition.Paginated {
		return burst.StatementResult{}, fmt.Errorf("%w: output %q renders %s, not a document",
			ErrNotRenderable, output, out.Renderer)
	}

	view, err := s.svc.Render(ctx, r, Request{Output: output, Params: params}, pr)
	if err != nil {
		return burst.StatementResult{}, err
	}

	doc, rows, err := toDocument(r, out, view)
	if err != nil {
		return burst.StatementResult{}, err
	}
	if doc.Header, err = s.furniture(ctx, out.Header); err != nil {
		return burst.StatementResult{}, err
	}
	if doc.Footer, err = s.furniture(ctx, out.Footer); err != nil {
		return burst.StatementResult{}, err
	}

	var buf bytes.Buffer
	if err := s.renderer.Render(ctx, doc, &buf); err != nil {
		return burst.StatementResult{}, err
	}
	return burst.StatementResult{Document: buf.Bytes(), Rows: rows}, nil
}

// placeholder matches {{ .page }} and {{ .pages }} however they are spaced,
// so the template has one spelling of each to replace.
var placeholder = regexp.MustCompile(`\{\{\s*\.(pages?)\s*\}\}`)

// furniture resolves a header or footer: its text with the placeholders in
// the template's spelling, or the source of the template it names. A template
// that has gone since the report was published fails the render rather than
// printing the built-in line in its place — a statement without the letterhead
// it was designed with is not the document somebody signed off.
func (s *Statements) furniture(ctx context.Context, f definition.Furniture) (document.Furniture, error) {
	if f.Template == "" {
		return document.Furniture{Text: placeholder.ReplaceAllString(f.Text, "{{$1}}")}, nil
	}
	if s.templates == nil {
		return document.Furniture{}, fmt.Errorf("%w: template %q, and no templates are configured",
			ErrNotRenderable, f.Template)
	}
	t, err := s.templates.Template(ctx, f.Template)
	if err != nil {
		return document.Furniture{}, fmt.Errorf("%w: %v", ErrNotRenderable, err)
	}
	return document.Furniture{Template: t.Source}, nil
}

// toDocument maps a rendered view onto the paginated model.
func toDocument(r definition.Report, out definition.Output, view View) (document.Document, int, error) {
	charts := Printable(view)
	table, ok := firstTable(view)
	if !ok && len(charts) == 0 {
		// A paginated output with neither is a page of headings. Refusing
		// beats delivering an empty PDF that looks like a customer who was
		// billed nothing.
		//
		// A layout of charts alone is a different thing — a dashboard on paper
		// — and it used to be refused here too, because charts were dropped
		// before this line could see them.
		return document.Document{}, 0, fmt.Errorf("%w: output %q has nothing to print",
			ErrNotRenderable, out.Name)
	}

	doc := document.Document{
		Title:  r.Heading(),
		Period: view.Description,
		Org:    document.Org{Name: r.Folder},
		Page:   page(out.Page),
		Charts: charts,
		Colors: view.Colors,
		// Empty rather than nil, for the reason every other list on the wire
		// is: a nil marshals as null, and the template reading it gets `none`
		// where it expected a list.
		Columns: []document.Column{},
		Groups:  []document.Group{},
	}
	if ok {
		doc.Columns = printedColumns(table)
		doc.Groups = []document.Group{{
			Label:    view.Title,
			Rows:     table.Rows,
			Subtotal: subtotals(view, table),
		}}
	}
	return doc, len(table.Rows), doc.Validate()
}

func firstTable(view View) (Block, bool) {
	for _, b := range view.Blocks {
		if b.Kind == string(definition.TableBlock) {
			return b, true
		}
	}
	return Block{}, false
}

func printedColumns(table Block) []document.Column {
	cols := make([]document.Column, 0, len(table.Columns))
	for _, c := range table.Columns {
		align := c.Align
		if align == "" {
			align = "left"
		}
		cols = append(cols, document.Column{Field: c.Label, Label: c.Label, Align: align,
			Bars: c.Bars, Spark: c.Spark, Shades: c.Shades})
	}
	return cols
}

// subtotals carries the report's own stat tiles onto the statement's total
// row, so the figure a customer reads at the bottom is the one the engine
// computed rather than a second sum of the rows that were printed.
func subtotals(view View, table Block) map[string]string {
	right := ""
	for _, c := range table.Columns {
		if c.Align == "right" {
			right = c.Label
		}
	}
	if right == "" {
		return nil
	}
	for _, b := range view.Blocks {
		if b.Kind == string(definition.StatBlock) && b.Value != "" {
			return map[string]string{right: b.Value}
		}
	}
	return nil
}

func page(spec definition.PageSpec) document.Page {
	return document.Page{
		Size:        paper(spec.Size),
		Orientation: spec.Orientation,
		MarginMM:    millimetres(spec.Margins),
	}
}
