// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for datasourcelift.go.

package definition_test

import (
	"net/url"
	"strings"
	"testing"

	"github.com/gsoultan/cronos/internal/core/definition"
	"github.com/gsoultan/cronos/internal/platform/secret"
)

type lifted map[string]string

func (l lifted) Secret(name string) (string, bool) { v, ok := l[name]; return v, ok }

/*
Every credential leaves the text, and what is left resolves back to a string the
driver reads as the original.

Compared after percent-decoding for URL forms, because a |url reference encodes
on the way out and `p!ss` comes back as `p%21ss` — the same password to every
URL parser, and not the same bytes.
*/
func TestLiftedCredentialsResolveToTheSameConnection(t *testing.T) {
	cases := []struct {
		driver, dsn string
		secrets     []string // values that must not survive in the lifted text
		url         bool
	}{
		{"postgres", "postgres://report:hunter2@db:5432/wh?sslmode=require", []string{"report", "hunter2"}, true},
		{"postgres", "postgresql://report:p%40ss%2Fw0rd@db/wh", []string{"report", "p%40ss"}, true},
		{"postgres", "postgres://report:p@ss@db/wh", []string{"report", "p@ss"}, true},
		{"postgres", "postgres://db/wh?user=report&password=hunter2&sslmode=disable", []string{"report", "hunter2"}, true},
		{"postgres", "host=db port=5432 user=report password=hunter2 dbname=wh", []string{"report", "hunter2"}, false},
		{"postgres", "host=db user='report' password='a b\\'c' dbname=wh", []string{"report", "a b"}, false},
		{"mysql", "report:hun:ter2@tcp(db:3306)/wh?parseTime=true", []string{"report", "hun:ter2"}, false},
		{"mysql", "report:p@ss@tcp(db)/wh", []string{"report", "p@ss"}, false},
		{"sqlserver", "sqlserver://sa:Str0ng!@db:1433?database=wh", []string{"sa:", "Str0ng"}, true},
		{"sqlserver", "server=db;user id=sa;password={a;b};database=wh", []string{"=sa", "a;b"}, false},
		{"mssql", "server=db;UID=sa;PWD=hunter2", []string{"=sa", "hunter2"}, false},
		{"snowflake", "report:hun:ter2@acme-xy123/wh/public?warehouse=bi", []string{"report", "hun:ter2"}, false},
		{"bigquery", "bigquery://acme/sales?location=EU&credentials=eyJ0eXBlIjoic2VydmljZV9hY2NvdW50In0%3D", []string{"eyJ0eXBl"}, true},
	}
	for _, c := range cases {
		src := definition.DataSource{Name: "wh", Driver: c.driver, DSN: c.dsn}
		out, values := src.Lift()
		for _, s := range c.secrets {
			if strings.Contains(out.DSN, s) {
				t.Errorf("%s: %q still in %q", c.dsn, s, out.DSN)
			}
		}
		from := lifted{}
		for _, v := range values {
			from[v.Secret] = v.Value
		}
		back, err := secret.Resolve(out.DSN, from)
		if err != nil {
			t.Fatalf("%s: %v", c.dsn, err)
		}
		if c.url {
			back, _ = url.PathUnescape(back)
			want, _ := url.PathUnescape(c.dsn)
			if back != want {
				t.Errorf("%s: resolved to %q", c.dsn, back)
			}
			continue
		}
		if back != c.dsn {
			t.Errorf("%s: resolved to %q", c.dsn, back)
		}
	}
}

// What is already a reference, or is a file, is not touched, and lifting twice
// lifts nothing the second time.
func TestLiftLeavesReferencesAndFilesAlone(t *testing.T) {
	for _, src := range []definition.DataSource{
		{Name: "wh", Driver: "postgres", DSN: "postgres://${secret:wh_user|url}:${secret:wh_password|url}@db/wh"},
		{Name: "wh", Driver: "postgres", DSN: "${secret:warehouse_dsn}"},
		{Name: "wh", Driver: "postgres", DSN: "postgres://db/wh"},
		{Name: "wh", Driver: "sqlite", DSN: "file:cronos-demo?mode=memory&cache=shared"},
		{Name: "wh", Driver: "mysql", DSN: "${secret:u}:${secret:p}@tcp(db)/wh"},
		{Name: "lake", Driver: "object-store", URI: "s3://b/x", Credentials: definition.CredentialChain},
		{Name: "lake", Driver: "object-store", URI: "s3://b/x", Credentials: "${secret:lake_credentials}"},
	} {
		out, values := src.Lift()
		if len(values) != 0 || out.DSN != src.DSN || out.Credentials != src.Credentials {
			t.Errorf("%+v lifted %v into %+v", src, values, out)
		}
	}

	once, _ := definition.DataSource{Name: "wh", Driver: "postgres",
		DSN: "postgres://report:hunter2@db/wh"}.Lift()
	if again, more := once.Lift(); len(more) != 0 || again.DSN != once.DSN {
		t.Errorf("a second lift took %v", more)
	}
}

func TestLiftAnObjectStoresCredentials(t *testing.T) {
	src := definition.DataSource{Name: "lake", Driver: "object-store", URI: "s3://b/x",
		Credentials: "key_id=AKIA1;secret=wJal"}
	out, values := src.Lift()
	if out.Credentials != "${secret:lake_credentials}" || len(values) != 1 ||
		values[0] != (definition.Lifted{Part: "credentials", Secret: "lake_credentials", Value: "key_id=AKIA1;secret=wJal"}) {
		t.Errorf("lifted %+v into %q", values, out.Credentials)
	}
}
