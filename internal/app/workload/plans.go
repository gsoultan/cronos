// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// PlanStore keeps the latest plan read for each statement.

package workload

import (
	"context"
	"time"

	"github.com/gsoultan/cronos/internal/core/workload"
)

// PlanStore keeps the latest plan read for each statement, by organization,
// project, source and fingerprint. Never a row of data: an inspection holds
// plan shapes, counts and normalized conditions.
type PlanStore interface {
	// SavePlan replaces what is kept for the inspection's statement.
	SavePlan(ctx context.Context, in workload.Inspection) error
	// Plans reads the inspections of one fingerprint in an organization.
	// Projects narrows it; nil means every project in the organization.
	Plans(ctx context.Context, org string, projects []string, fingerprint string) ([]workload.Inspection, error)
	// OrgPlans reads every inspection in an organization, for an audit.
	// Projects narrows it as Plans does.
	OrgPlans(ctx context.Context, org string, projects []string) ([]workload.Inspection, error)
	// PrunePlans removes inspections read before a time.
	PrunePlans(ctx context.Context, before time.Time) (int64, error)
}
