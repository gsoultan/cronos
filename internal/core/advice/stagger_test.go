// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests that schedules starting together on one database are spread out, and what each reader sees.

package advice_test

import (
	"strings"
	"testing"
	"time"

	"github.com/gsoultan/cronos/internal/core/advice"
	"github.com/gsoultan/cronos/internal/core/workload"
)

func weekdays(h, m int) []time.Time {
	var out []time.Time
	for d := 7; d <= 11; d++ { // 2026-12-07 is a Monday
		out = append(out, time.Date(2026, 12, d, h, m, 0, 0, time.UTC))
	}
	return out
}

func scheduled(project, name, report string, h, m int) advice.Scheduled {
	return advice.Scheduled{Project: project, Name: name, Report: report, Timezone: "UTC",
		Cron: "0 6 * * 1-5", Fires: weekdays(h, m)}
}

func ran(project, source, report string, ms float64, origins ...workload.Origin) workload.Query {
	return workload.Query{Project: project, Source: source, Driver: "postgres", Fingerprint: report + "-fp",
		Reports: []string{report}, Origins: origins, Runs: 5, MeanMS: ms}
}

var warehouse = func(project, source string) string { return "postgres db:5432/warehouse" }

func TestSpreadMovesSchedulesThatStartTogetherOnOneDatabase(t *testing.T) {
	sch := []advice.Scheduled{
		scheduled("finance", "daily-ar", "ar", 6, 0),
		scheduled("finance", "daily-gl", "gl", 6, 0),
		scheduled("sales", "pipeline", "pipe", 6, 0),
		scheduled("sales", "late", "late", 9, 0), // another minute
	}
	qs := []workload.Query{
		ran("finance", "wh", "ar", 420_000, workload.Schedule),
		ran("finance", "wh", "gl", 1_000, workload.Schedule, workload.Portal),
		ran("sales", "dw", "pipe", 2_000, workload.Schedule),
		ran("sales", "dw", "late", 2_000, workload.Schedule),
	}
	recs := advice.Combine(advice.Spread(sch, qs, warehouse), warehouse)
	if len(recs) != 1 {
		t.Fatalf("want one recommendation for the database, got %d: %+v", len(recs), recs)
	}
	r := recs[0]
	if r.Kind != advice.Stagger || r.Title != "Stagger 3 schedules starting at 06:00 UTC" || len(r.Projects) != 2 {
		t.Fatalf("got %+v", r)
	}
	if r.Severity != advice.Medium || r.Saving.RunsPerWeek != 15 {
		t.Fatalf("seven minutes of queries five times a week is medium: %+v", r)
	}
	want := map[string]string{"daily-ar": "0 6 * * 1-5", "daily-gl": "7 6 * * 1-5", "pipeline": "12 6 * * 1-5"}
	for _, m := range r.Moves {
		if want[m.Schedule] != m.To {
			t.Errorf("%s: want %q, got %q", m.Schedule, want[m.Schedule], m.To)
		}
	}
	for _, c := range r.Evidence {
		if strings.Contains(c.Detail, "pipeline") || strings.Contains(c.Detail, "daily") {
			t.Errorf("evidence names a schedule: %s", c.Detail)
		}
	}
	mine := advice.Within(recs, []string{"sales"})
	if len(mine) != 1 || len(mine[0].Moves) != 1 || mine[0].Moves[0].Schedule != "pipeline" || mine[0].OtherProjects != 1 {
		t.Fatalf("a sales reader sees its own schedule and finance as a count: %+v", mine)
	}
}

func TestSpreadLeavesAloneWhatIsQuickOrNeverRan(t *testing.T) {
	sch := []advice.Scheduled{
		scheduled("finance", "a", "a", 6, 0),
		scheduled("finance", "b", "b", 6, 0),
		scheduled("finance", "never", "never", 6, 0),
	}
	qs := []workload.Query{
		ran("finance", "wh", "a", 500, workload.Schedule),
		ran("finance", "wh", "b", 500, workload.Schedule),
		ran("finance", "wh", "never", 500, workload.Portal), // opened, never scheduled
	}
	if recs := advice.Spread(sch, qs, warehouse); len(recs) != 0 {
		t.Fatalf("two quick schedules are not worth moving: %+v", recs)
	}
}

func TestSpreadOnlyRewritesAPlainMinuteAndHour(t *testing.T) {
	sch := []advice.Scheduled{
		scheduled("p", "a", "a", 23, 55), scheduled("p", "b", "b", 23, 55), scheduled("p", "c", "c", 23, 55),
	}
	sch[0].Cron, sch[1].Cron, sch[2].Cron = "55 23 * * *", "*/5 23 * * *", "55 23 * * *"
	qs := []workload.Query{
		ran("p", "s", "a", 100, workload.Schedule), ran("p", "s", "b", 100, workload.Schedule),
		ran("p", "s", "c", 100, workload.Schedule),
	}
	recs := advice.Spread(sch, qs, warehouse)
	if len(recs) != 1 {
		t.Fatalf("got %+v", recs)
	}
	got := map[string]advice.Move{}
	for _, m := range recs[0].Moves {
		got[m.Schedule] = m
	}
	if got["b"].To != "" || got["b"].By != 5 {
		t.Errorf("an interval is moved by hand: %+v", got["b"])
	}
	if got["c"].To != "" || got["c"].By != 10 {
		t.Errorf("past midnight is moved by hand: %+v", got["c"])
	}
}
