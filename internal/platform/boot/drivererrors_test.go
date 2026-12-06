// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for package boot covering drivererrors.

package boot

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"time"

	"github.com/gsoultan/cronos/internal/adapter/driver/registry"
)

/*
A driver's own error sentence, and the password it was handed.

POST /v1/datasources/{name}/test returns the driver's message to the browser
verbatim, deliberately: only the driver knows whether this was a wrong
password, a closed port or a database that is not there, and "could not
connect" is the same three words for all three. That is the right call and it
rests on something nobody here controls — whether the driver quotes the DSN it
was given back at you.

Every source driver is caduceus now, where caduceus speaks the database, and
its documentation says a connection string that does not parse is never quoted
and a failed connect names host, port, user and database but never the
password. sqlite has nothing to say. A promise in a README is still not a test. A dependency bump that starts echoing the
connection string turns an endpoint an editor can call into a way to read the
warehouse password out of a project they can already edit — and every existing
test would still pass, because the endpoint's behaviour would not have changed
at all.

The parse failures are the interesting half. A driver that cannot make sense
of a string is the one most likely to show you the string.
*/
func TestNoDriverPutsThePasswordInItsError(t *testing.T) {
	t.Parallel()

	// Distinctive, so a substring match cannot be a coincidence, and shaped
	// like something somebody would actually set.
	const pw = "Xq7-warehouse-secret-Zt2"

	for _, c := range []struct {
		what   string
		driver string
		dsn    string
	}{
		// Refused: the connection is attempted and fails.
		{"postgres, refused", "postgres",
			"postgres://cronos:" + pw + "@127.0.0.1:1/cronos?sslmode=disable"},
		{"mysql, refused", "mysql",
			"mysql://cronos:" + pw + "@127.0.0.1:1/cronos?tls=disable"},
		{"mysql dsn form, refused", "mysql",
			"cronos:" + pw + "@tcp(127.0.0.1:1)/cronos"},
		{"sqlserver, refused", "sqlserver",
			"sqlserver://cronos:" + pw + "@127.0.0.1:1?database=cronos"},

		// Unparseable: the driver never gets as far as a socket, and has the
		// whole string in hand at the moment it gives up.
		{"postgres, bad port", "postgres",
			"postgres://cronos:" + pw + "@127.0.0.1:notaport/cronos"},
		{"postgres, bad option", "postgres",
			"postgres://cronos:" + pw + "@127.0.0.1:5432/c?sslmode=nonsense"},
		{"mysql, bad port", "mysql",
			"mysql://cronos:" + pw + "@127.0.0.1:notaport/c"},
		{"mysql, bad option", "mysql",
			"mysql://cronos:" + pw + "@127.0.0.1:3306/c?tls=nonsense"},
		{"mysql dsn form, bad port", "mysql",
			"cronos:" + pw + "@tcp(127.0.0.1:notaport)/c"},
		{"sqlserver, bad port", "sqlserver",
			"sqlserver://cronos:" + pw + "@127.0.0.1:notaport?database=c"},
		{"sqlserver, bad option", "sqlserver",
			"sqlserver://cronos:" + pw + "@127.0.0.1:1?encrypt=nonsense"},
		{"sqlserver ado form, bad port", "sqlserver",
			"server=127.0.0.1,notaport;user id=cronos;password=" + pw},

		// sqlite takes its settings in the string too.
		{"sqlite, unopenable", "sqlite",
			"file:/no-such-directory-here/db?_pragma=busy_timeout(" + pw + ")"},
	} {
		t.Run(c.what, func(t *testing.T) {
			t.Parallel()

			// Open and Ping both, because which one refuses varies by driver:
			// some parse in Open, others not until the first connection. Whichever speaks, it is the sentence the browser gets.
			db, err := sql.Open(registry.SQLDriver(c.driver), c.dsn)
			if err != nil {
				assertQuiet(t, "Open", err, pw)
				return
			}
			defer func() { _ = db.Close() }()

			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			err = db.PingContext(ctx)
			if err == nil {
				t.Fatalf("%s connected — this DSN was meant to fail", c.what)
			}
			assertQuiet(t, "Ping", err, pw)
		})
	}
}

func assertQuiet(t *testing.T, from string, err error, pw string) {
	t.Helper()
	if strings.Contains(err.Error(), pw) {
		t.Fatalf("%s returned the password in its error, and /v1/datasources/{name}/test "+
			"sends that to a browser:\n  %s", from, err)
	}
}
