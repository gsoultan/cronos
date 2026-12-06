// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Plan proposes a move without changing anything.

package move

import (
	"context"
	"slices"
	"strings"

	codec "github.com/gsoultan/cronos/internal/adapter/codec/yaml"
	"github.com/gsoultan/cronos/internal/app/publish"
	"github.com/gsoultan/cronos/internal/core/definition"
	"github.com/gsoultan/cronos/internal/core/principal"
	"github.com/gsoultan/cronos/internal/core/tables"
	"github.com/gsoultan/cronos/internal/core/translate"
)

// Plan proposes moving every dataset that reads from to read to instead.
//
// It reads both databases' catalogues and measures the source's tables, and
// writes nothing anywhere.
func (s *Service) Plan(ctx context.Context, pr principal.Principal, from, to string) (Plan, error) {
	p, err := s.ends(pr, from, to)
	if err != nil {
		return p, err
	}
	uses, readers := map[string][]tables.Use{}, map[string][]string{}
	var moving []definition.Dataset
	for _, ds := range s.catalog.Datasets() {
		if !reads(ds, from) {
			continue
		}
		moving = append(moving, ds)
		u, err := translate.Read(ds.Query, p.FromDatabase)
		if err != nil {
			continue // Translate says the same, on the dataset's own row
		}
		for _, t := range u.Tables {
			uses[t.Name] = append(uses[t.Name], tables.UsesOf(u, t.Name)...)
			readers[t.Name] = appendOnce(readers[t.Name], ds.Name)
		}
	}
	for _, name := range sortedKeys(uses) {
		if tp, ok := s.planTable(ctx, p, name, uses[name], readers[name]); ok {
			p.Tables = append(p.Tables, tp)
		}
	}
	finals := Finals(p)
	for _, ds := range moving {
		dp := s.planDataset(ctx, pr, p, ds, finals)
		p.Datasets = append(p.Datasets, dp)
		for _, r := range dp.Reports {
			p.Reports = appendOnce(p.Reports, r)
		}
	}
	return p, nil
}

// planTable proposes one table. A name the source has no table for — a
// common table expression, a view of another schema — is left out.
func (s *Service) planTable(ctx context.Context, p Plan, name string, uses []tables.Use, readers []string) (TablePlan, bool) {
	tp := TablePlan{Source: name, Target: targetName(name, p.FromDatabase), Datasets: readers}
	t, err := s.databases.Describe(ctx, tables.Place{Source: p.From, Database: p.FromDatabase, Table: name})
	if err != nil {
		return tp, false
	}
	tp.Table = t
	distinct, date := tables.Wanted(t, uses)
	if tp.Stats, err = s.databases.Measure(ctx, tables.Place{Source: p.From, Database: p.FromDatabase, Table: name},
		t, distinct, date); err != nil {
		tp.Problem = err.Error()
		return tp, true
	}
	tp.Tuning = tables.Tune(t, uses, tp.Stats, p.ToDatabase)
	if tp.DDL, err = tables.Create(named(t, tp.Target), tp.Tuning, tp.Stats, p.ToDatabase); err != nil {
		tp.Problem = err.Error()
	}
	_, err = s.databases.Describe(ctx, tables.Place{Source: p.To, Database: p.ToDatabase, Table: tp.Target})
	tp.Exists = err == nil
	return tp, true
}

// planDataset translates one dataset, with FINAL after every table finals
// names.
func (s *Service) planDataset(ctx context.Context, pr principal.Principal, p Plan, ds definition.Dataset,
	finals []string) DatasetPlan {
	dp := DatasetPlan{Name: ds.Name, Title: ds.Title, Original: ds.Query, Reports: readersOf(s.catalog.Reports(), ds.Name)}
	if raw, err := s.documents.Get(ctx, pr, codec.KindDataset, ds.Name); err == nil {
		dp.Version = publish.Version(raw)
	}
	if len(ds.Sources) != 1 {
		dp.Problem = "It reads several sources at once. Move it by hand."
		return dp
	}
	moved, err := Translate(ds, p.FromDatabase, p.ToDatabase, finals)
	if err != nil {
		dp.Problem = err.Error()
		return dp
	}
	dp.Query, dp.RowScopes = moved.Query, moved.RowScopes
	if u, err := translate.Read(moved.Query.SQL, p.ToDatabase); err == nil {
		for _, t := range u.Tables {
			dp.Tables = appendOnce(dp.Tables, t.Name)
		}
	}
	return dp
}

// Finals are the target tables a report must read with FINAL: ClickHouse's
// copies of tables whose rows change.
func Finals(p Plan) []string {
	var out []string
	for _, t := range p.Tables {
		if p.ToDatabase == translate.ClickHouse && t.Tuning.Updates() {
			out = append(out, t.Target)
		}
	}
	return out
}

// targetName drops the source's default schema, as a translation does: a
// table read as public.orders is orders in the target.
func targetName(name string, from translate.Database) string {
	schema, bare := tables.Split(name)
	if schema == "" || strings.EqualFold(schema, from.DefaultSchema()) {
		return bare
	}
	return name
}

func named(t tables.Table, name string) tables.Table {
	t.Name = name
	return t
}

func readersOf(reports []definition.Report, dataset string) []string {
	out := []string{}
	for _, r := range reports {
		if slices.Contains(r.Datasets(), dataset) {
			out = append(out, r.Name)
		}
	}
	return out
}

func appendOnce(list []string, s string) []string {
	if slices.Contains(list, s) {
		return list
	}
	return append(list, s)
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}
