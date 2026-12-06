// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Service moves a project's reports between datasources.

package move

import (
	"fmt"

	"github.com/gsoultan/cronos/internal/app/run"
	"github.com/gsoultan/cronos/internal/core/definition"
	"github.com/gsoultan/cronos/internal/core/principal"
	"github.com/gsoultan/cronos/internal/core/translate"
)

// Service moves a project's reports from one datasource to another.
type Service struct {
	catalog   Catalog
	datasets  run.Datasets
	engines   run.Engines
	databases Databases
	documents Documents
	publisher Publisher
	history   History
}

// New wires a Service for one project.
func New(c Catalog, d run.Datasets, e run.Engines, db Databases, docs Documents, p Publisher) *Service {
	return &Service{catalog: c, datasets: d, engines: e, databases: db, documents: docs, publisher: p}
}

// WithHistory lets a move be undone, where earlier versions are kept.
func (s *Service) WithHistory(h History) *Service {
	s.history = h
	return s
}

// ends checks the caller and the two sources, and says what each speaks.
func (s *Service) ends(pr principal.Principal, from, to string) (Plan, error) {
	if !pr.CanAdminProject() {
		return Plan{}, fmt.Errorf("%w: moving reports writes into a database, which is for a project's administrators", ErrForbidden)
	}
	p := Plan{From: from, To: to}
	if from == to {
		return p, fmt.Errorf("%w: %q is both ends", ErrSource, from)
	}
	var err error
	if p.FromDatabase, err = s.speaks(from); err != nil {
		return p, err
	}
	p.ToDatabase, err = s.speaks(to)
	return p, err
}

// speaks is the SQL a source reads, refusing one read through the federation
// engine: a file or a spreadsheet has no tables to copy into or out of.
func (s *Service) speaks(name string) (translate.Database, error) {
	for _, d := range s.catalog.DataSources() {
		if d.Name != name {
			continue
		}
		if d.Federated() {
			return "", fmt.Errorf("%w: %q is read through files or a spreadsheet, not a database", ErrSource, name)
		}
		db, err := translate.ForDriver(d.Driver)
		if err != nil {
			return "", fmt.Errorf("%w: %v", ErrSource, err)
		}
		return db, nil
	}
	return "", fmt.Errorf("%w: no datasource %q", ErrSource, name)
}

// reads reports whether ds reads source.
func reads(ds definition.Dataset, source string) bool {
	for _, r := range ds.Sources {
		if r.Ref == source {
			return true
		}
	}
	return false
}
