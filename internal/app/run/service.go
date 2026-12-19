// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Service renders reports.

package run

import (
	"time"

	"context"
	"errors"
	"fmt"

	"github.com/gsoultan/cronos/internal/core/definition"
	"github.com/gsoultan/cronos/internal/core/principal"
	"github.com/gsoultan/cronos/internal/core/query"
	"github.com/gsoultan/cronos/internal/core/workload"
)

// Engine is how one dataset's queries are compiled and run.
//
// Both together, because they are one decision. A dataset lives in a database,
// and that database determines the SQL to write as much as it determines where
// to send it — pairing a Postgres builder with a SQLite connection produces
// statements that parse and bind the wrong values.
type Engine struct {
	Executor Executor
	Builder  query.Builder
}

// Engines resolves the engine for a dataset.
//
// A port rather than a field, because "which database does this dataset live
// in" is a deployment's answer and not this package's. A single-source
// deployment implements it with one engine and never notices.
type Engines interface {
	Engine(ctx context.Context, ds definition.Dataset) (Engine, error)
}

// Service renders reports.
type Service struct {
	datasets Datasets
	engines  Engines
	basemaps Basemaps
	// now is the clock a timeline's today is read from: the wall clock,
	// unless a test needs a day that stays put.
	now func() time.Time
	// shared, when set, lets callers asking the same thing share one run;
	// see WithSharing.
	shared *shared
}

// New wires a Service.
func New(d Datasets, e Engines) *Service {
	return &Service{datasets: d, engines: e, now: time.Now}
}

// WithClock replaces the clock a timeline's today is read from.
func (s *Service) WithClock(now func() time.Time) *Service { s.now = now; return s }

// WithBasemaps adds the tile providers a map's basemap may name. Without it a
// map draws URL basemaps only — see templateTiles.
func (s *Service) WithBasemaps(b Basemaps) *Service { s.basemaps = b; return s }

// One is an Engines that answers with the same engine for everything.
//
// What a deployment reading a single database wants, and what the tests use.
// Written here rather than in each caller so "there is only one database" is a
// stated configuration rather than an assumption spread across the code.
type One struct{ Only Engine }

// Engine returns the one engine, whatever was asked for.
func (o One) Engine(context.Context, definition.Dataset) (Engine, error) {
	return o.Only, nil
}

// Request is what a caller asks for.
type Request struct {
	// Output names the profile to render. Empty means the first interactive
	// one, which is what an embedded viewer wants without having to know the
	// author's naming.
	Output string
	// Params are the dataset parameters the caller supplied.
	Params map[string]any
	// Filters are the report's shared filters, as sent.
	Filters map[string]query.FilterValue
	// Compare is what a trended stat's change is measured against: the
	// period before (empty or "previous") or the same period a year earlier
	// ("year"). See Comparison.
	Compare Comparison
}

// Render runs every block of r and returns what a viewer draws. With sharing
// on, each block's query is answered by the same query another screen already
// ran within the report's live interval; see shared.
func (s *Service) Render(ctx context.Context, r definition.Report, req Request,
	pr principal.Principal) (View, error) {

	ctx = workload.WithReport(ctx, r.Name)
	if s.shared != nil {
		ctx = withLive(ctx, r.LiveEvery())
	}
	return s.render(ctx, r, req, pr)
}

func (s *Service) render(ctx context.Context, r definition.Report, req Request,
	pr principal.Principal) (View, error) {

	out, err := pick(r, req.Output)
	if err != nil {
		return View{}, err
	}
	if !req.Compare.Valid() {
		return View{}, fmt.Errorf("%w: compare %q, want previous or year",
			query.ErrBadArgument, req.Compare)
	}
	ctx = withComparison(ctx, req.Compare)

	params, err := applyOverrides(r, req.Params)
	if err != nil {
		return View{}, err
	}
	filters := query.Filters{Defs: r.Filters, Values: req.Filters}

	view := View{Title: r.Heading(), Description: r.Description, Filters: filterViews(r),
		Live: int(r.LiveEvery() / time.Second), Colors: r.Colors}
	for i, blk := range out.Layout {
		own := s.control(ctx, r, out, blk, filters)
		b, err := s.block(ctx, r, blk, params, own, pr)
		if err != nil {
			return View{}, err
		}
		if b.Kind == string(definition.ChartBlock) && b.Map == nil && out.Renderer == definition.Interactive {
			if ds, err := s.datasets.Dataset(ctx, blk.DatasetFor(r.Dataset)); err == nil {
				b.Picks = chartPicks(r, blk, ds, req.Filters)
				if on := drillOn(blk, ds); len(on) > 0 {
					b.Drill = &Drill{Output: out.Name, Block: i, On: on}
				}
			}
		}
		if b.Map != nil {
			at := mapAt{out: out, i: i, params: params, filters: filters, own: own, values: req.Filters}
			if b.Map, err = s.mapped(ctx, r, at, b.Map, pr); err != nil {
				return View{}, err
			}
		}
		view.Blocks = append(view.Blocks, b)
	}
	return view, nil
}

// tiles resolves a basemap, and says why when it cannot be.
//
// After the block's rows are read and closed rather than while they are open:
// a provider can take a network round trip to answer, and a connection held
// across it is one the next report waits for.
func (s *Service) tiles(ctx context.Context, b definition.Basemap, around Bounds) (*Tiles, string) {
	var (
		t   *Tiles
		err error
	)
	if s.basemaps != nil {
		t, err = s.basemaps.Tiles(ctx, b, around)
	} else {
		t, err = templateTiles(b)
	}
	if err == nil {
		return t, ""
	}
	var u Unavailable
	if errors.As(err, &u) {
		return nil, u.Reason
	}
	return nil, "The basemap could not be loaded, so the map is drawn without it."
}

// backdrop is the basemap a printed map is drawn over, where the deployment
// may print one; nil otherwise, and nil when it cannot be had. A PDF is not
// held back for its streets: the map is printed over paper instead, and the
// operator is told why in the log.
func (s *Service) backdrop(ctx context.Context, b definition.Basemap, around Bounds) *Backdrop {
	bd, ok := s.basemaps.(Backdrops)
	if !ok {
		return nil
	}
	d, err := bd.Backdrop(ctx, b, around)
	if err != nil {
		return nil
	}
	return d
}

func pick(r definition.Report, name string) (definition.Output, error) {
	if name != "" {
		out, ok := r.Output(name)
		if !ok {
			return definition.Output{}, fmt.Errorf("%w: report %q has no output %q",
				ErrNotRenderable, r.Name, name)
		}
		// A spreadsheet output describes sheets, not a layout, so drawing it
		// means walking an empty list and answering with a report that has no
		// blocks in it. That is what this did: two hundred, a title, and
		// nothing — for a host application asking a reasonable question by the
		// wrong route, and for the reader in front of it, neither of whom is
		// told anything. Statements and Workbook both refuse the outputs they
		// cannot produce; this is the third door and it was open.
		if out.Renderer == definition.Spreadsheet {
			return definition.Output{}, fmt.Errorf(
				"%w: output %q of report %q renders %s, which is a file rather than a view",
				ErrNotRenderable, name, r.Name, out.Renderer)
		}
		return out, nil
	}
	out, ok := r.Rendered(definition.Interactive)
	if !ok {
		return definition.Output{}, fmt.Errorf("%w: report %q has nothing a browser draws",
			ErrNotRenderable, r.Name)
	}
	return out, nil
}

// applyOverrides folds the report's own parameter narrowing over the caller's.
//
// A pinned override wins and says so. Silently ignoring it would be worse: the
// caller would see a report that does not match what they asked for and have
// no way to learn why.
func applyOverrides(r definition.Report, in map[string]any) (map[string]any, error) {
	out := make(map[string]any, len(in)+len(r.Params))
	for name, o := range r.Params {
		if o.Default != nil {
			out[name] = o.Default
		}
	}
	for name, v := range in {
		if r.Pinned(name) {
			return nil, fmt.Errorf("%w: report %q pins %q", ErrPinned, r.Name, name)
		}
		out[name] = v
	}
	return out, nil
}

func filterViews(r definition.Report) []Filter {
	out := make([]Filter, 0, len(r.Filters))
	for _, f := range r.Filters {
		out = append(out, Filter{
			Name: f.Name, Label: f.Label, Type: string(f.Type), Values: f.Values,
			Control: string(f.Operated()),
		})
	}
	return out
}

// block compiles and runs one block.
func (s *Service) block(ctx context.Context, r definition.Report, blk definition.Block,
	params map[string]any, filters query.Filters, pr principal.Principal) (Block, error) {

	if blk.Kind == definition.TextBlock {
		return Block{Kind: string(blk.Kind), Title: blk.Heading(), Value: blk.Text,
			Style: blk.TextStyle()}, nil
	}

	ctx = workload.WithBlock(ctx, blk.Heading())
	ds, err := s.datasets.Dataset(ctx, blk.DatasetFor(r.Dataset))
	if err != nil {
		return Block{}, err
	}
	engine, err := s.engines.Engine(ctx, ds)
	if err != nil {
		return Block{}, err
	}
	var out Block
	switch {
	case blk.Chart.Binned():
		out, err = s.histogram(ctx, blk, ds, engine, params, filters, pr)
	case blk.Kind == definition.StatBlock && blk.Trend != nil:
		out, err = s.trended(ctx, blk, ds, engine, params, filters, pr)
	default:
		out, err = s.run(ctx, blk, ds, engine, params, filters, pr)
	}
	if err != nil {
		return Block{}, err
	}
	if blk.Today && out.XAxis != nil && out.Spans != nil {
		out.Today = todayOn(*out.XAxis, s.now())
	}
	out.reference(blk)
	out.writeAs(blk, ds)
	out.Width = string(blk.Width)
	return out, nil
}

// run compiles one block, runs it once, and reads what came back.
func (s *Service) run(ctx context.Context, blk definition.Block, ds definition.Dataset,
	engine Engine, params map[string]any, filters query.Filters, pr principal.Principal) (Block, error) {

	plan, cov, err := engine.Builder.BuildBlock(ds, blk, params, filters, pr)
	if err != nil {
		return Block{}, err
	}
	rows, err := engine.Executor.Execute(ctx, plan)
	if err != nil {
		return Block{}, fmt.Errorf("%w: block %q: %v", ErrExecute, blk.Heading(), err)
	}
	defer rows.Close()

	return read(blk, ds, rows, coverage(cov))
}

func coverage(c query.Coverage) *Coverage {
	if len(c.Applied) == 0 && len(c.Ignored) == 0 {
		return nil
	}
	return &Coverage{Applied: c.Applied, Ignored: c.Ignored}
}
