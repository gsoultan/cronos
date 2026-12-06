// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// The statements a summary's reports ran before it, so the ones after are new.

package workload

import (
	"context"
	"slices"
	"time"

	"github.com/gsoultan/cronos/internal/core/advice"
	"github.com/gsoultan/cronos/internal/core/workload"
)

// known is every statement r's reports ran on its sources in the window
// before now, by workload.StatementID: what a report pointed at a summary
// ran before it was, and so not what it runs from the summary.
func (s *Service) known(ctx context.Context, org string, r advice.Recommendation,
	now time.Time) ([]string, error) {

	rollups, err := s.store.Rollups(ctx, org, nil, now.AddDate(0, 0, -MaxDays))
	if err != nil {
		return nil, err
	}
	var out []string
	for _, ro := range rollups {
		id := workload.StatementID(ro.Project, ro.Source, ro.Fingerprint)
		if slices.Contains(out, id) {
			continue
		}
		for _, sh := range r.Projects {
			if sh.Project == ro.Project && sh.Source == ro.Source && slices.Contains(sh.Reports, ro.Report) {
				out = append(out, id)
				break
			}
		}
	}
	return out, nil
}
