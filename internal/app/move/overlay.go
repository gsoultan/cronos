// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// overlay is a project's datasets with some of them as a move would leave
// them.

package move

import (
	"context"

	"github.com/gsoultan/cronos/internal/app/run"
	"github.com/gsoultan/cronos/internal/core/definition"
	"github.com/gsoultan/cronos/internal/core/translate"
)

// overlay answers the moved definition of a dataset it holds and the stored
// one of any other, so a report can be rendered as it would be after a move
// before anything is published.
type overlay struct {
	base  run.Datasets
	moved map[string]definition.Dataset
}

func (o overlay) Dataset(ctx context.Context, name string) (definition.Dataset, error) {
	if ds, ok := o.moved[name]; ok {
		return ds, nil
	}
	return o.base.Dataset(ctx, name)
}

// relocated is ds reading to instead of from, with its SQL replaced.
func relocated(ds definition.Dataset, from, to string, query string, scopes []string) definition.Dataset {
	ds.Sources = append([]definition.SourceRef(nil), ds.Sources...)
	for i, r := range ds.Sources {
		if r.Ref == from {
			ds.Sources[i].Ref = to
		}
	}
	ds.Query = query
	ds.RowLevelSecurity = append([]definition.RowScope(nil), ds.RowLevelSecurity...)
	for i := range ds.RowLevelSecurity {
		if i < len(scopes) {
			ds.RowLevelSecurity[i].Predicate = scopes[i]
		}
	}
	return ds
}

// translatedAll is every dataset reading from, as a move would leave it.
func (s *Service) translatedAll(p Plan, finals []string) (map[string]definition.Dataset, error) {
	out := map[string]definition.Dataset{}
	for _, ds := range s.catalog.Datasets() {
		if !reads(ds, p.From) || len(ds.Sources) != 1 {
			continue
		}
		t, err := Translate(ds, p.FromDatabase, p.ToDatabase, finals)
		if err != nil {
			return nil, err
		}
		out[ds.Name] = relocated(ds, p.From, p.To, t.Query.SQL, sqlOf(t.RowScopes))
	}
	return out, nil
}

func sqlOf(ts []translate.Translation) []string {
	out := make([]string, len(ts))
	for i, t := range ts {
		out[i] = t.SQL
	}
	return out
}
