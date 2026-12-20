// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Where a datasource's database lives, without the credentials to reach it.

package registry

import (
	"net/url"
	"regexp"
	"strings"
)

/*
Location names the physical database a source reads: its driver, host, port
and database, and never its user or password. Two sources in two projects
with one Location are one database, and an index on it is one decision for
both. Empty when the source is unknown or its DSN cannot be read that far.
*/
func (r *Registry) Location(name string) string {
	r.mu.RLock()
	s, ok := r.sources[name]
	r.mu.RUnlock()
	if !ok {
		return ""
	}
	return Locate(s.def.Driver, s.def.DSN)
}

var mysqlTCP = regexp.MustCompile(`@tcp\(([^)]+)\)/([^?]*)`)

// snowflakeAt reads gosnowflake's "user:password@account/database/schema".
var snowflakeAt = regexp.MustCompile(`^[^@/]*@([^/?]+)/([^/?]*)`)

// Locate is Location for a driver and DSN.
func Locate(driver, dsn string) string {
	if strings.Contains(dsn, "${") || dsn == "" {
		return ""
	}
	if m := mysqlTCP.FindStringSubmatch(dsn); m != nil {
		return join(driver, m[1], m[2])
	}
	if m := snowflakeAt.FindStringSubmatch(dsn); m != nil && driver == "snowflake" {
		return join(driver, strings.ToLower(m[1]), m[2])
	}
	if u, err := url.Parse(dsn); err == nil && u.Host != "" {
		db := strings.Trim(u.Path, "/")
		if db == "" {
			db = u.Query().Get("database")
		}
		return join(driver, strings.ToLower(u.Host), db)
	}
	if strings.Contains(dsn, "=") && !strings.HasPrefix(dsn, "file:") {
		kv := keywords(dsn)
		if kv["host"] != "" {
			return join(driver, kv["host"]+port(kv["port"]), kv["dbname"])
		}
	}
	if driver == "sqlite" {
		path, _, _ := strings.Cut(strings.TrimPrefix(dsn, "file:"), "?")
		return "sqlite " + path
	}
	return ""
}

func join(driver, host, db string) string {
	if db == "" {
		return driver + " " + host
	}
	return driver + " " + host + "/" + db
}

func port(p string) string {
	if p == "" {
		return ""
	}
	return ":" + p
}

// keywords reads Postgres's "host=db port=5432 dbname=x" form.
func keywords(dsn string) map[string]string {
	out := map[string]string{}
	for _, f := range strings.Fields(dsn) {
		if k, v, ok := strings.Cut(f, "="); ok {
			out[strings.ToLower(k)] = strings.Trim(v, "'")
		}
	}
	return out
}
