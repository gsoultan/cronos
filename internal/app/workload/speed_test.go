// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests that a report's speed is read only by those who may read its project.

package workload_test

import (
	"context"
	"errors"
	"testing"

	appwl "github.com/gsoultan/cronos/internal/app/workload"
	"github.com/gsoultan/cronos/internal/core/principal"
)

func TestReportSpeedIsTheCallersProjectsAndNamesItsFix(t *testing.T) {
	svc := appwl.NewService(slowScans())
	ctx := context.Background()
	admin := principal.Principal{OrgID: "acme", ProjectID: "finance", ProjectRole: principal.ProjectAdmin}
	s, err := svc.Speed(ctx, admin, "", "finance-report", 7)
	if err != nil || s.Opens != 500 || len(s.Fixes) != 1 || s.PredictedMS >= s.P95MS {
		t.Fatalf("finance's report with its index: %v %+v", err, s)
	}
	if _, err := svc.Speed(ctx, admin, "sales", "sales-report", 7); !errors.Is(err, appwl.ErrNotAllowed) {
		t.Fatalf("a finance admin read sales: %v", err)
	}
	viewer := principal.Principal{OrgID: "acme", ProjectID: "finance", ProjectRole: principal.ProjectViewer}
	if _, err := svc.Speed(ctx, viewer, "", "finance-report", 7); !errors.Is(err, appwl.ErrNotAllowed) {
		t.Fatalf("a viewer read the speed: %v", err)
	}
	owner := principal.Principal{OrgID: "acme", OrgRole: principal.OrgOwner}
	if s, _ := svc.Speed(ctx, owner, "sales", "sales-report", 7); s.Opens != 500 {
		t.Fatalf("the owner reads any project's: %+v", s)
	}
}
