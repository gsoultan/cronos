// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Service answers what an organization's queries cost, to those allowed to ask.

package workload

import (
	"context"
	"errors"
	"time"

	"github.com/gsoultan/cronos/internal/core/advice"
	"github.com/gsoultan/cronos/internal/core/principal"
	"github.com/gsoultan/cronos/internal/core/workload"
)

// ErrNotAllowed is a caller with no reading of the performance pages. The API
// answers it as not found, so a refusal does not confirm a project exists.
var ErrNotAllowed = errors.New("workload: not allowed")

// MaxDays bounds the window a read may ask for; it is what is kept.
const MaxDays = 31

// Service answers what queries cost, to those allowed to ask.
type Service struct {
	store   Store
	now     func() time.Time
	locate  Locator
	change  Changer
	measure Remeasurer
	times   Timetable
	// background runs a fix off the request; tests run it in place.
	background func(func())
}

// NewService reads from store.
func NewService(store Store) *Service {
	return &Service{store: store, now: time.Now, background: func(f func()) { go f() }}
}

// Changing lets the service run fixes through change, and measure them
// through the recorder.
func (s *Service) Changing(change Changer, measure Remeasurer) *Service {
	s.change, s.measure = change, measure
	return s
}

// Timing has the audit read org's schedules, to find those that start
// together on one database.
func (s *Service) Timing(t Timetable) *Service {
	s.times = t
	return s
}

// Locating has recommendations combined across the projects that read one
// physical database, which locator names.
func (s *Service) Locating(locator Locator) *Service {
	s.locate = locator
	return s
}

/*
Scope is which projects of the caller's organization they may read.

An organization owner or administrator reads every project, or the one they
name. A project administrator reads their own project and nothing else. Anyone
else reads nothing — and that includes a platform administrator, who is not
mentioned here because none of the checks consulted mentions them: the
deployment's operator sees what the organization's members choose to show
them by adding them, and no more.

Nil projects with a nil error means every project in the organization.
*/
func Scope(pr principal.Principal, project string) ([]string, error) {
	switch {
	case pr.OrgID == "":
		return nil, ErrNotAllowed
	case pr.CanAdminOrg() && project == "":
		return nil, nil
	case pr.CanAdminOrg():
		return []string{project}, nil
	case pr.CanAdminProject() && (project == "" || project == pr.ProjectID):
		return []string{pr.ProjectID}, nil
	}
	return nil, ErrNotAllowed
}

// Queries is every statement the caller may see that ran in the last days,
// costliest first.
func (s *Service) Queries(ctx context.Context, pr principal.Principal,
	days int, project string) ([]workload.Query, error) {

	projects, err := Scope(pr, project)
	if err != nil {
		return nil, err
	}
	return s.queries(ctx, pr.OrgID, projects, days)
}

// queries is what the projects of org ran in the last days; nil projects is
// all of them. Callers have already decided the reader may see them.
func (s *Service) queries(ctx context.Context, org string, projects []string,
	days int) ([]workload.Query, error) {

	days = min(max(days, 1), MaxDays)
	since := s.now().Add(-time.Duration(days) * 24 * time.Hour).UTC().Truncate(time.Hour)
	rollups, err := s.store.Rollups(ctx, org, projects, since)
	if err != nil {
		return nil, err
	}
	sts, err := s.store.Statements(ctx, org, projects)
	if err != nil {
		return nil, err
	}
	byID := make(map[string]workload.Statement, len(sts))
	for _, st := range sts {
		byID[workload.StatementID(st.Project, st.Source, st.Fingerprint)] = st
	}
	return workload.Summarize(rollups, byID), nil
}

// Plans is the latest plan read for a statement, in each project and source
// the caller may see that ran it. Empty until the statement has run slowly.
func (s *Service) Plans(ctx context.Context, pr principal.Principal,
	project, fingerprint string) ([]workload.Inspection, error) {

	projects, err := Scope(pr, project)
	if err != nil {
		return nil, err
	}
	return s.store.Plans(ctx, pr.OrgID, projects, fingerprint)
}

/*
Recommendations audits the statements that ran in the last days, with the
latest plan read for each: what to change, costliest first.

The audit reads the whole organization, so that a change to a database
several projects read is one recommendation whose saving is all of theirs.
What comes back is only the caller's part: shares of projects outside their
scope are dropped and counted, never named, and a recommendation that touches
none of their projects is not returned at all. A fix made since its plans
were read is left out until they are read again.
*/
func (s *Service) Recommendations(ctx context.Context, pr principal.Principal,
	days int, project string) ([]advice.Recommendation, error) {

	projects, err := Scope(pr, project)
	if err != nil {
		return nil, err
	}
	all, err := s.audit(ctx, pr.OrgID, days)
	if err != nil {
		return nil, err
	}
	mine := advice.Within(all, projects)
	if pr.CanAdminOrg() {
		for i := range mine {
			mine[i].Runnable = s.runsOn(pr.OrgID, mine[i]) != nil
		}
	}
	return mine, nil
}

// audit is every recommendation for org, combined across the projects that
// share a database, less the fixes already made.
func (s *Service) audit(ctx context.Context, org string, days int) ([]advice.Recommendation, error) {
	days = min(max(days, 1), MaxDays)
	qs, err := s.queries(ctx, org, nil, days)
	if err != nil {
		return nil, err
	}
	plans, err := s.store.OrgPlans(ctx, org, nil)
	if err != nil {
		return nil, err
	}
	made, err := s.store.Applied(ctx, org, s.now().AddDate(0, 0, -MaxDays))
	if err != nil {
		return nil, err
	}
	recs := advice.Audit(advice.Input{Days: days, Queries: qs, Plans: plans, Now: s.now()})
	if s.times != nil {
		recs = append(recs, advice.Spread(s.times.Scheduled(org, s.now()), qs, s.where(org))...)
	}
	return pending(advice.Combine(recs, s.where(org)), made, plans), nil
}

// where names the database a project's source reads, or nothing when the
// service has no locator.
func (s *Service) where(org string) func(project, source string) string {
	return func(project, source string) string {
		if s.locate == nil {
			return ""
		}
		return s.locate.Locate(org, project, source)
	}
}

// Recommendation is the one recommendation id, as the caller may see it, or
// ErrNoSuchFix.
func (s *Service) Recommendation(ctx context.Context, pr principal.Principal, id string) (advice.Recommendation, error) {
	projects, err := Scope(pr, "")
	if err != nil {
		return advice.Recommendation{}, err
	}
	all, err := s.audit(ctx, pr.OrgID, 7)
	if err != nil {
		return advice.Recommendation{}, err
	}
	for _, r := range advice.Within(all, projects) {
		if r.ID == id {
			return r, nil
		}
	}
	return advice.Recommendation{}, ErrNoSuchFix
}
