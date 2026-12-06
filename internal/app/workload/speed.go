// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// How long one report takes to open, for its Speed tab.

package workload

import (
	"context"

	"github.com/gsoultan/cronos/internal/core/advice"
	"github.com/gsoultan/cronos/internal/core/principal"
)

/*
Speed is how long report takes to open in project, block by block, with the
recommendations that would make it faster.

The project is the caller's own when none is named. The same reading rule as
the rest of the performance pages: a project administrator reads their own
project, an organization administrator any of the organization's.
*/
func (s *Service) Speed(ctx context.Context, pr principal.Principal, project, report string, days int) (advice.ReportSpeed, error) {
	if project == "" {
		project = pr.ProjectID
	}
	projects, err := Scope(pr, project)
	if err != nil {
		return advice.ReportSpeed{}, err
	}
	if projects == nil {
		projects = []string{project}
	}
	days = min(max(days, 1), MaxDays)
	rollups, err := s.store.Rollups(ctx, pr.OrgID, projects, s.now().AddDate(0, 0, -days))
	if err != nil {
		return advice.ReportSpeed{}, err
	}
	all, err := s.audit(ctx, pr.OrgID, days)
	if err != nil {
		return advice.ReportSpeed{}, err
	}
	return advice.Speed(project, report, days, rollups, advice.Within(all, projects)), nil
}
