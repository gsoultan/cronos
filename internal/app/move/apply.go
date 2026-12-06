// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Move publishes the datasets reading the new source.

package move

import (
	"context"
	"fmt"

	codec "github.com/gsoultan/cronos/internal/adapter/codec/yaml"
	"github.com/gsoultan/cronos/internal/app/publish"
	"github.com/gsoultan/cronos/internal/core/definition"
	"github.com/gsoultan/cronos/internal/core/principal"
)

/*
Move publishes each dataset in edits reading to instead of from: every one,
or — if any fails — none.

Before anything is stored, every report reading one of them is rendered as
it will be after; a report that would not render refuses the whole move,
which is the moment to learn that a table was not copied or a note was not
acted on, rather than at six in the morning from the report's reader.
*/
func (s *Service) Move(ctx context.Context, pr principal.Principal, from, to string, edits []Edit,
	finals []string) ([]Moved, error) {
	p, err := s.ends(pr, from, to)
	if err != nil {
		return nil, err
	}
	moved, err := s.prepared(p, edits, finals)
	if err != nil {
		return nil, err
	}
	for _, r := range s.catalog.Reports() {
		if !readsAny(r, moved) {
			continue
		}
		if c := s.check(ctx, pr, p, r, moved); c.Problem != "" {
			return nil, fmt.Errorf("%w: report %q: %s", ErrRefused, r.Name, c.Problem)
		}
	}
	var done []Moved
	originals := map[string][]byte{}
	for _, e := range edits {
		m, raw, err := s.publishOne(ctx, pr, p, e, moved[e.Dataset])
		if err != nil {
			s.rollback(ctx, pr, done, originals)
			return nil, fmt.Errorf("dataset %q: %w", e.Dataset, err)
		}
		done, originals[e.Dataset] = append(done, m), raw
	}
	return done, nil
}

// prepared is each edited dataset as the move will publish it.
func (s *Service) prepared(p Plan, edits []Edit, finals []string) (map[string]definition.Dataset, error) {
	all, err := s.translatedAll(p, finals)
	if err != nil {
		return nil, err
	}
	out := map[string]definition.Dataset{}
	for _, e := range edits {
		ds, ok := all[e.Dataset]
		if !ok {
			return nil, fmt.Errorf("%w: %q does not read %q alone", ErrSource, e.Dataset, p.From)
		}
		if e.Query != "" {
			ds.Query = e.Query
		}
		for i, sc := range e.RowScopes {
			if i < len(ds.RowLevelSecurity) && sc != "" {
				ds.RowLevelSecurity[i].Predicate = sc
			}
		}
		out[e.Dataset] = ds
	}
	return out, nil
}

// publishOne stores one moved dataset, if it is still the version reviewed.
func (s *Service) publishOne(ctx context.Context, pr principal.Principal, p Plan, e Edit,
	ds definition.Dataset) (Moved, []byte, error) {
	raw, err := s.documents.Get(ctx, pr, codec.KindDataset, e.Dataset)
	if err != nil {
		return Moved{}, nil, err
	}
	before := publish.Version(raw)
	if e.Version != "" && e.Version != before {
		return Moved{}, nil, ErrStale
	}
	next, err := codec.Moved(raw, p.From, p.To, ds)
	if err != nil {
		return Moved{}, nil, err
	}
	res, err := s.publisher.PublishIf(ctx, next, pr, before)
	if err != nil {
		return Moved{}, nil, err
	}
	return Moved{Dataset: e.Dataset, Before: before, After: res.Version}, raw, nil
}

// rollback puts back what a failed move had already published. Best effort:
// a dataset somebody changed in the moment between is left as they made it.
func (s *Service) rollback(ctx context.Context, pr principal.Principal, done []Moved, originals map[string][]byte) {
	for _, m := range done {
		_, _ = s.publisher.PublishIf(ctx, originals[m.Dataset], pr, m.After)
	}
}

func readsAny(r definition.Report, moved map[string]definition.Dataset) bool {
	for _, name := range r.Datasets() {
		if _, ok := moved[name]; ok {
			return true
		}
	}
	return false
}
