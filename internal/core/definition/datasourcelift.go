// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Lifts secrets out of a datasource's DSN and URL into references.

package definition

import (
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

/*
Lift takes every literal username, password and object-store credential out of
the datasource, and returns it with ${secret:…} references in their place and
the values it took.

A definition is stored, versioned, backed up and read back by editors. A
password written inline — allowed, and what a first deployment does — was kept
in all of those in the clear. Lifted, the values go to the project's vault,
sealed, and the definition keeps only names: `postgres://report:hunter2@db/wh`
is stored as
`postgres://${secret:wh_user|url}:${secret:wh_password|url}@db/wh`.

The one invariant: resolving the references against the lifted values gives
back a connection string that connects exactly as the original did. Where that
cannot be promised — a value that is already partly a reference, userinfo that
does not percent-decode — the text is left as it was rather than guessed at.

The names are `<source>_user`, `<source>_password` and `<source>_credentials`,
the ones the portal's datasource wizard already stores a typed password under.
A source that is a file — sqlite, duckdb — has no account and is returned as
it is.
*/
func (d DataSource) Lift() (DataSource, []Lifted) {
	l := lifter{source: d.Name}
	if d.Federated() {
		d.Credentials = l.whole(d.Credentials)
		return d, l.out
	}
	d.DSN = l.dsn(d.Driver, d.DSN)
	return d, l.out
}

// Inline reports whether the datasource still holds a credential in the clear.
func (d DataSource) Inline() bool {
	_, lifted := d.Lift()
	return len(lifted) > 0
}

// lifter gathers what one Lift took.
type lifter struct {
	source string
	out    []Lifted
}

var (
	urlScheme = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*$`)
	// Postgres keyword/value: `host=db user=report password='a b'`.
	pgKeyword = regexp.MustCompile(
		`(?i)(\b(user|password)\s*=\s*)('(?:[^'\\]|\\.)*'|[^\s']+)`)
	// SQL Server's ADO form: `server=db;user id=report;password={a;b}`.
	adoKeyword = regexp.MustCompile(
		`(?i)((?:^|;)\s*(user id|uid|user|password|pwd)\s*=\s*)(\{(?:[^}]|\}\})*\}|"[^"]*"|'[^']*'|[^;]*)`)
)

func (l *lifter) dsn(driver, s string) string {
	if i := strings.Index(s, "://"); i > 0 && urlScheme.MatchString(s[:i]) {
		return l.url(s, i+len("://"))
	}
	switch driver {
	case "mysql", "snowflake":
		// gosnowflake reads `user:password@account/db` the way go-sql-driver
		// reads MySQL's: last /, last @ before it, first :, all as written.
		return l.mysql(s)
	case "postgres":
		return l.keywords(s, pgKeyword)
	case "sqlserver", "mssql":
		return l.keywords(s, adoKeyword)
	}
	// sqlite, duckdb: a path. Nothing in one is an account.
	return s
}

// url lifts the userinfo of a URL, and a user or password in its query.
func (l *lifter) url(s string, start int) string {
	rest := s[start:]
	end := strings.IndexByte(rest, '?')
	if end < 0 {
		end = len(rest)
	}
	out := s[:start]
	// The last @ before the query, as Go's URL parser takes it: a password
	// with an unescaped @ in it is still a password.
	if at := strings.LastIndexByte(rest[:end], '@'); at >= 0 {
		out += l.userinfo(rest[:at]) + rest[at:end]
	} else {
		out += rest[:end]
	}
	if end < len(rest) {
		out += "?" + l.query(rest[end+1:])
	}
	return out
}

func (l *lifter) userinfo(ui string) string {
	user, pass, has := cutOutside(ui, ':')
	user = l.decoded("user", user, url.PathUnescape)
	if !has {
		return user
	}
	return user + ":" + l.decoded("password", pass, url.PathUnescape)
}

// query lifts user= and password=, which Postgres and SQL Server URLs accept
// in place of userinfo, and BigQuery's credentials=, a service account key.
func (l *lifter) query(q string) string {
	pairs := strings.Split(q, "&")
	for i, p := range pairs {
		k, v, ok := strings.Cut(p, "=")
		if !ok {
			continue
		}
		switch strings.ToLower(k) {
		case "user":
			pairs[i] = k + "=" + l.decoded("user", v, url.QueryUnescape)
		case "password":
			pairs[i] = k + "=" + l.decoded("password", v, url.QueryUnescape)
		case "credentials":
			pairs[i] = k + "=" + l.decoded("credentials", v, url.QueryUnescape)
		}
	}
	return strings.Join(pairs, "&")
}

// decoded lifts a percent-encoded value, leaving a |url reference that encodes
// it again on the way out.
func (l *lifter) decoded(part, v string, unescape func(string) (string, error)) string {
	if v == "" || unresolved(v) {
		return v
	}
	plain, err := unescape(v)
	if err != nil {
		// Not valid encoding, so what the driver makes of it is not known
		// here. Left alone rather than changed into something else.
		return v
	}
	return l.keep(part, plain, true)
}

/*
mysql lifts from go-sql-driver's `user:password@tcp(host)/db`, found the way
that driver finds it: the last / is the database, the last @ before it ends the
account, and the first : splits user from password. Taken as written, because
the driver takes it as written.
*/
func (l *lifter) mysql(s string) string {
	slash := strings.LastIndexByte(s, '/')
	if slash < 0 {
		return s
	}
	at := strings.LastIndexByte(s[:slash], '@')
	if at < 0 {
		return s
	}
	user, pass, has := cutOutside(s[:at], ':')
	out := l.literal("user", user)
	if has {
		out += ":" + l.literal("password", pass)
	}
	return out + s[at:]
}

// keywords lifts from a key=value form. A quoted value keeps its quotes and
// lifts what is inside them, exactly as written, so resolving puts back the
// same characters.
func (l *lifter) keywords(s string, re *regexp.Regexp) string {
	return re.ReplaceAllStringFunc(s, func(m string) string {
		sub := re.FindStringSubmatch(m)
		head, key, value := sub[1], strings.ToLower(sub[2]), sub[3]
		part := "user"
		if key == "password" || key == "pwd" {
			part = "password"
		}
		if len(value) >= 2 && strings.ContainsRune(`'"{`, rune(value[0])) {
			inner := value[1 : len(value)-1]
			return head + value[:1] + l.literal(part, inner) + value[len(value)-1:]
		}
		return head + l.literal(part, value)
	})
}

// literal lifts a value the driver reads as written.
func (l *lifter) literal(part, v string) string {
	if strings.TrimSpace(v) == "" || unresolved(v) {
		return v
	}
	return l.keep(part, v, false)
}

// whole lifts an object store's credentials as one value. Mixed ones — some
// pairs already a reference — are left: a reference inside a secret is not
// resolved again.
func (l *lifter) whole(creds string) string {
	if creds == "" || creds == CredentialChain || unresolved(creds) {
		return creds
	}
	return l.keep("credentials", creds, false)
}

/*
keep records a value and returns the reference that reads it.

One name per part. The same value lifted twice — a user in the userinfo and
again in the query — reads the same secret; a different one gets a numbered
name rather than overwriting the first, since a connection string that said two
things is not this function's to settle.
*/
func (l *lifter) keep(part, value string, inURL bool) string {
	base := l.source + "_" + part
	name := base
	for n := 2; ; n++ {
		have, ok := l.lifted(name)
		if !ok {
			break
		}
		if have == value {
			return reference(name, inURL)
		}
		name = base + "_" + strconv.Itoa(n)
	}
	l.out = append(l.out, Lifted{Part: part, Secret: name, Value: value})
	return reference(name, inURL)
}

func (l *lifter) lifted(name string) (string, bool) {
	for _, have := range l.out {
		if have.Secret == name {
			return have.Value, true
		}
	}
	return "", false
}

func reference(name string, inURL bool) string {
	if inURL {
		return "${secret:" + name + "|url}"
	}
	return "${secret:" + name + "}"
}

// cutOutside is strings.Cut, ignoring a separator inside a ${…} reference —
// whose own colon is not the one between a user and a password.
func cutOutside(s string, sep byte) (before, after string, found bool) {
	depth := 0
	for i := 0; i < len(s); i++ {
		switch {
		case strings.HasPrefix(s[i:], "${"):
			depth++
			i++
		case s[i] == '}' && depth > 0:
			depth--
		case s[i] == sep && depth == 0:
			return s[:i], s[i+1:], true
		}
	}
	return s, "", false
}
