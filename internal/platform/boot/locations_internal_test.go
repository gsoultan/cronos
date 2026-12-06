// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests that a project's source is located by the project serving it, and
// that what cannot be named honestly is not named at all.

package boot

import "testing"

func TestLocationsAnswerForTheProjectThatServesTheSource(t *testing.T) {
	s := &sources{driver: "postgres", dsn: "postgres://u:secret@db.acme:5432/warehouse"}
	l := locations{
		{org: "acme", project: "finance"}: {tenant: tenant{"acme", "finance"}, locate: s.location},
		{org: "acme", project: "sales"}:   {tenant: tenant{"acme", "sales"}},
	}
	if got := l.Locate("acme", "finance", "default"); got != "postgres db.acme:5432/warehouse" {
		t.Fatalf("the configured database: %q", got)
	}
	for _, c := range [][3]string{
		{"acme", "finance", "pg+mysql"}, // a federation reads several
		{"acme", "sales", "default"},    // a project with no recorder
		{"globex", "finance", "default"},
	} {
		if got := l.Locate(c[0], c[1], c[2]); got != "" {
			t.Fatalf("%v located at %q", c, got)
		}
	}
}
