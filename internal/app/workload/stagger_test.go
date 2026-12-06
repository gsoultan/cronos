// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests that schedules starting together are found across an organization's projects.

package workload_test

import (
	"context"
	"testing"
	"time"

	appwl "github.com/gsoultan/cronos/internal/app/workload"
	"github.com/gsoultan/cronos/internal/core/advice"
	"github.com/gsoultan/cronos/internal/core/principal"
	"github.com/gsoultan/cronos/internal/core/workload"
)

type timetable map[string][]advice.Scheduled

func (t timetable) Scheduled(org string, _ time.Time) []advice.Scheduled { return t[org] }

func TestSchedulesStartingTogetherAreFoundAcrossProjects(t *testing.T) {
	m := &memStore{}
	hour := time.Now().UTC().Truncate(time.Hour)
	at := hour.Add(24 * time.Hour)
	var sch []advice.Scheduled
	for _, p := range []string{"finance", "sales", "ops"} {
		stmt := workload.Normalize("SELECT count(*) FROM " + p)
		fp := workload.Fingerprint(stmt)
		m.rollups = append(m.rollups, workload.Rollup{Key: workload.Key{Org: "acme", Project: p, Source: "pg",
			Fingerprint: fp, Report: p + "-daily", Origin: workload.Schedule, Hour: hour}, Runs: 1, TotalMS: 20_000})
		m.statements = append(m.statements, workload.Statement{Org: "acme", Project: p, Source: "pg",
			Driver: "postgres", Fingerprint: fp, SQL: stmt})
		sch = append(sch, advice.Scheduled{Project: p, Name: p + "-at-six", Report: p + "-daily",
			Cron: "0 6 * * *", Timezone: "UTC", Fires: []time.Time{at}})
	}
	svc := appwl.NewService(m).Locating(oneDatabase{}).Timing(timetable{"acme": sch})
	ctx := context.Background()
	owner, err := svc.Recommendations(ctx, principal.Principal{OrgID: "acme", OrgRole: principal.OrgOwner}, 7, "")
	if err != nil || len(owner) != 1 || owner[0].Kind != advice.Stagger || len(owner[0].Moves) != 3 {
		t.Fatalf("the owner sees one stagger for all three: %v %+v", err, owner)
	}
	admin, _ := svc.Recommendations(ctx, principal.Principal{OrgID: "acme", ProjectID: "sales", ProjectRole: principal.ProjectAdmin}, 7, "")
	if len(admin) != 1 || len(admin[0].Moves) != 1 || admin[0].Moves[0].Schedule != "sales-at-six" || admin[0].OtherProjects != 2 {
		t.Fatalf("sales sees its own schedule, and the others as a count: %+v", admin)
	}
}
