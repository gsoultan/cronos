// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// hidden is what an error about a resolved connection string must not show: its
// password, as written and as a URL would carry it.

package registry

import (
	"net/url"

	"github.com/gsoultan/cronos/internal/core/definition"
)

/*
hidden is what an error about a resolved connection string must not show: its
password, as written and as a URL would carry it.

Found the way publishing finds one to seal (definition.DataSource.Lift), so the
two cannot disagree about where a password sits in a DSN. The username stays:
"password authentication failed for user report" is the sentence somebody
fixing a connection needs, and only an editor of the source ever reads it.
*/
func hidden(name, driver, dsn string) []string {
	_, lifted := definition.DataSource{Name: name, Driver: driver, DSN: dsn}.Lift()
	var out []string
	for _, l := range lifted {
		if l.Secretive() {
			out = append(out, l.Value, url.QueryEscape(l.Value), url.PathEscape(l.Value))
		}
	}
	return out
}
