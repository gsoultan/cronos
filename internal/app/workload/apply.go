// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Making a recommended fix, by Cronos or by hand, and measuring it after.

package workload

import (
	"context"
	"errors"
	"time"

	"github.com/gsoultan/cronos/internal/core/advice"
	"github.com/gsoultan/cronos/internal/core/principal"
	"github.com/gsoultan/cronos/internal/core/workload"
)

var (
	// ErrNoSuchFix is a recommendation the caller cannot see, or no longer
	// recommended. Answered as not found.
	ErrNoSuchFix = errors.New("workload: no such recommendation")
	// ErrNotRunnable is a fix Cronos may not run: written to be run by a
	// person, or on a database none of whose sources allow schema changes.
	ErrNotRunnable = errors.New("workload: Cronos may not run this fix")
	// ErrRunning is a fix already being run.
	ErrRunning = errors.New("workload: this fix is already running")
)

// ApplyTimeout bounds one fix. An index on a large table builds for a while,
// and one that has not finished in this long is better stopped and looked at.
const ApplyTimeout = 2 * time.Hour

// share is where a fix is run: one project's source on the database.
type share struct{ project, source string }

/*
Apply makes a recommended fix and starts measuring it.

By hand records that somebody ran it themselves; anyone who may read the
recommendation may say so. By Cronos runs it, in the background, on a source
reading that database that allows schema changes; only an administrator of the
organization may ask, because the database is every project's that reads it.
Either way, what the statements had run that hour is kept as the baseline,
and their plans are read again on their next run.
*/
func (s *Service) Apply(ctx context.Context, pr principal.Principal, id, how string) (advice.Applied, error) {
	projects, err := Scope(pr, "")
	if err != nil {
		return advice.Applied{}, err
	}
	if how != advice.ByHand && how != advice.ByCronos {
		return advice.Applied{}, ErrNotRunnable
	}
	if how == advice.ByCronos && !pr.CanAdminOrg() {
		return advice.Applied{}, ErrNotAllowed
	}
	r, err := s.find(ctx, pr.OrgID, projects, id)
	if err != nil {
		return advice.Applied{}, err
	}
	var on *share
	if how == advice.ByCronos {
		if on = s.runsOn(pr.OrgID, r); on == nil {
			return advice.Applied{}, ErrNotRunnable
		}
	}
	a, err := s.made(ctx, pr, r, how)
	if err != nil || on == nil {
		return a, err
	}
	s.background(func() { s.run(a, *on) })
	return a, nil
}

// find is the recommendation id, as the caller sees it, unless a fix for it
// is still running.
func (s *Service) find(ctx context.Context, org string, projects []string, id string) (advice.Recommendation, error) {
	made, err := s.store.Applied(ctx, org, s.now().Add(-ApplyTimeout))
	if err != nil {
		return advice.Recommendation{}, err
	}
	for _, a := range made {
		if a.ID == id && a.Status == advice.Running {
			return advice.Recommendation{}, ErrRunning
		}
	}
	all, err := s.audit(ctx, org, 7)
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

// runsOn is a share whose source may have the fix run on it, or nil.
func (s *Service) runsOn(org string, r advice.Recommendation) *share {
	if s.change == nil || !r.Fix.Runnable() {
		return nil
	}
	for _, sh := range r.Projects {
		if s.change.MayChange(org, sh.Project, sh.Source) {
			return &share{sh.Project, sh.Source}
		}
	}
	return nil
}

// made records the fix with its baseline and has its plans read again.
func (s *Service) made(ctx context.Context, pr principal.Principal,
	r advice.Recommendation, how string) (advice.Applied, error) {

	if s.measure != nil {
		if err := s.measure.Flush(ctx); err != nil {
			return advice.Applied{}, err
		}
	}
	now := s.now().UTC()
	base, err := s.baseline(ctx, pr.OrgID, r, now)
	if err != nil {
		return advice.Applied{}, err
	}
	a := advice.Made(r, how, pr.Subject, now, base)
	a.Org = pr.OrgID
	if r.Kind == advice.Summary {
		if a.Known, err = s.known(ctx, pr.OrgID, r, now); err != nil {
			return advice.Applied{}, err
		}
	}
	if err := s.store.SaveApplied(ctx, a); err != nil {
		return advice.Applied{}, err
	}
	if how == advice.ByHand {
		s.again(a)
	}
	return a, nil
}

// baseline is what each of r's statements has run so far this hour.
func (s *Service) baseline(ctx context.Context, org string, r advice.Recommendation,
	now time.Time) (map[string]workload.Rollup, error) {

	rollups, err := s.store.Rollups(ctx, org, nil, now.Truncate(time.Hour))
	if err != nil {
		return nil, err
	}
	mine := map[string]bool{}
	for _, sh := range r.Projects {
		for _, fp := range sh.Statements {
			mine[workload.StatementID(sh.Project, sh.Source, fp)] = true
		}
	}
	out := map[string]workload.Rollup{}
	for _, ro := range rollups {
		id := workload.StatementID(ro.Project, ro.Source, ro.Fingerprint)
		if mine[id] {
			b := out[id]
			b.Merge(ro)
			out[id] = b
		}
	}
	return out, nil
}

// run runs a's statements on the share, one by one, and records the outcome.
// Detached from the request that asked: an index outlives a page.
func (s *Service) run(a advice.Applied, on share) {
	ctx, cancel := context.WithTimeout(context.Background(), ApplyTimeout)
	defer cancel()
	a.Status = advice.Done
	for _, stmt := range (advice.Fix{SQL: a.SQL}).Statements() {
		if err := s.change.Change(ctx, a.Org, on.project, on.source, stmt); err != nil {
			a.Status, a.Error = advice.Failed, err.Error()
			break
		}
	}
	_ = s.store.SaveApplied(context.Background(), a)
	if a.Status == advice.Done {
		s.again(a)
	}
}

func (s *Service) again(a advice.Applied) {
	if s.measure == nil {
		return
	}
	for _, sh := range a.Projects {
		for _, fp := range sh.Statements {
			s.measure.Again(a.Org, sh.Project, sh.Source, fp)
		}
	}
}

/*
Applied is the fixes made in the organization lately that the caller may
see, each with how its statements ran before and since: their part of it,
as with recommendations, and a count of the projects they cannot see.
*/
func (s *Service) Applied(ctx context.Context, pr principal.Principal, project string) ([]advice.Applied, error) {
	projects, err := Scope(pr, project)
	if err != nil {
		return nil, err
	}
	list, err := s.store.Applied(ctx, pr.OrgID, s.now().AddDate(0, 0, -MaxDays))
	if err != nil || len(list) == 0 {
		return nil, err
	}
	list = advice.AppliedWithin(list, projects)
	oldest := s.now()
	for _, a := range list {
		if a.At.Before(oldest) {
			oldest = a.At
		}
	}
	rollups, err := s.store.Rollups(ctx, pr.OrgID, projects, oldest.Truncate(time.Hour))
	if err != nil {
		return nil, err
	}
	for i := range list {
		list[i].Measured(rollups)
		list[i].Baseline, list[i].Known = nil, nil
	}
	return list, nil
}

/*
pending leaves out what a fix was made for since the plans that recommended
it were read: until a plan is read after the fix, there is no telling whether
it took, and recommending it again would be recommending it twice. A plan
read after, still recommending it, says it did not, and it comes back. A fix
that failed leaves it as it was.
*/
func pending(recs []advice.Recommendation, made []advice.Applied, plans []workload.Inspection) []advice.Recommendation {
	at := map[string]time.Time{}
	for _, a := range made {
		if a.Status != advice.Failed && a.At.After(at[a.ID]) {
			at[a.ID] = a.At
		}
	}
	read := map[string]time.Time{}
	for _, p := range plans {
		id := workload.StatementID(p.Project, p.Source, p.Fingerprint)
		if p.ReadAt.After(read[id]) {
			read[id] = p.ReadAt
		}
	}
	var out []advice.Recommendation
	for _, r := range recs {
		fixed, ok := at[r.ID]
		if ok && !readSince(r, read, fixed) {
			continue
		}
		out = append(out, r)
	}
	return out
}

// readSince says a plan of one of r's statements was read after t.
func readSince(r advice.Recommendation, read map[string]time.Time, t time.Time) bool {
	for _, sh := range r.Projects {
		for _, fp := range sh.Statements {
			if read[workload.StatementID(sh.Project, sh.Source, fp)].After(t) {
				return true
			}
		}
	}
	return false
}
