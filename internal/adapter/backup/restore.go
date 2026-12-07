// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Restore puts a backup back, with every cronos server stopped.

package backup

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"strings"
)

/*
Restore replaces cronos's tables with the backup's.

Run with every cronos server stopped, from `cronosd restore`: a server still
running would keep writing to tables while they are replaced, and its memory
of what it read would disagree with the database it now has.

Postgres: the dump --clean, replayed by psql in a single transaction, so a restore that fails
half-way changes nothing. Then every cronos table the backup does not contain
is dropped. That second step matters: a backup from before an update does not
have the tables the update added, and --clean only drops what the dump holds,
so those tables would survive with the newer version's rows in them — and be
adopted, stale, by the next update that creates them again.

SQLite: the file is replaced. The current file is kept beside it as
.before-restore, because the person restoring is having a bad day and an
undo is cheap.
*/
func (s *Store) Restore(ctx context.Context, from string) error {
	if _, err := os.Stat(from); err != nil {
		return fmt.Errorf("restore: %w", err)
	}
	switch s.driver {
	case "sqlite":
		return s.restoreFile(from)
	case "postgres", "pgx":
		kept, err := s.tablesIn(ctx, from)
		if err != nil {
			return err
		}
		if err := s.replay(ctx, from); err != nil {
			return err
		}
		return s.dropOthers(ctx, kept)
	}
	return ErrUnsupported
}

/*
replay turns the dump into SQL with pg_restore and runs it through psql in one
transaction, rather than letting pg_restore talk to the database itself.

Because the tools are often newer than the server — a host's postgresql-client
follows the distribution, the database does not — and a newer pg_dump writes
settings an older server has never heard of (pg_dump 17 begins with SET
transaction_timeout, which Postgres 16 refuses, and with it the whole
restore). Those lines only tune the session the restore runs in, so the ones
the server does not know are left out and everything else runs as dumped.
*/
func (s *Store) replay(ctx context.Context, from string) error {
	script, err := exec.CommandContext(ctx, "pg_restore", "--no-owner", "--clean", "--if-exists",
		"--file=-", from).Output()
	if err != nil {
		return fmt.Errorf("pg_restore: %w", err)
	}
	var kept bytes.Buffer
	for _, line := range bytes.SplitAfter(script, []byte("\n")) {
		if newerThanServer(line) {
			continue
		}
		kept.Write(line)
	}
	cmd := exec.CommandContext(ctx, "psql", "-X", "-q", "-v", "ON_ERROR_STOP=1", "--single-transaction",
		"--dbname="+pgDatabase(s.dsn))
	cmd.Env = append(os.Environ(), pgEnv(s.dsn)...)
	cmd.Stdin = &kept
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("restore: %v: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// sessionOnly are settings a newer pg_dump writes for its own session that an
// older server rejects.
var sessionOnly = [][]byte{[]byte("SET transaction_timeout")}

func newerThanServer(line []byte) bool {
	for _, p := range sessionOnly {
		if bytes.HasPrefix(line, p) {
			return true
		}
	}
	return false
}

// tablesIn lists the tables a dump holds, from pg_restore's table of contents.
func (s *Store) tablesIn(ctx context.Context, from string) (map[string]bool, error) {
	out, err := exec.CommandContext(ctx, "pg_restore", "--list", from).Output()
	if err != nil {
		return nil, fmt.Errorf("pg_restore --list: %w", err)
	}
	kept := map[string]bool{}
	for _, line := range strings.Split(string(out), "\n") {
		f := strings.Fields(line)
		for i := 0; i+2 < len(f); i++ {
			if f[i] == "TABLE" && f[i+1] != "DATA" {
				kept[f[i+2]] = true
			}
		}
	}
	if len(kept) == 0 {
		return nil, errors.New("restore: the backup holds no tables; refusing to restore it")
	}
	return kept, nil
}

// dropOthers drops every cronos_ table in the current schema the backup did
// not hold.
func (s *Store) dropOthers(ctx context.Context, kept map[string]bool) error {
	rows, err := s.db.QueryContext(ctx, `SELECT tablename FROM pg_tables
		WHERE schemaname = current_schema() AND tablename LIKE 'cronos\_%'`)
	if err != nil {
		return err
	}
	var names []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			rows.Close()
			return err
		}
		if !kept[n] {
			names = append(names, `"`+n+`"`)
		}
	}
	rows.Close()
	if len(names) == 0 {
		return nil
	}
	_, err = s.db.ExecContext(ctx, "DROP TABLE "+strings.Join(names, ", ")+" CASCADE")
	return err
}

// restoreFile copies the backup over the SQLite file the DSN names.
func (s *Store) restoreFile(from string) error {
	path := sqlitePath(s.dsn)
	if path == "" {
		return errors.New("restore: this SQLite store is in memory; there is no file to restore into")
	}
	if _, err := os.Stat(path); err == nil {
		if err := os.Rename(path, path+".before-restore"); err != nil {
			return err
		}
	}
	for _, side := range []string{"-wal", "-shm"} {
		_ = os.Remove(path + side)
	}
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// sqlitePath is the file a SQLite DSN names, or "" for memory.
func sqlitePath(dsn string) string {
	p := strings.TrimPrefix(dsn, "file:")
	p, query, _ := strings.Cut(p, "?")
	if p == "" || p == ":memory:" || strings.Contains(query, "mode=memory") {
		return ""
	}
	return p
}

// pgEnv turns a postgres:// DSN into the PG* variables libpq reads, so no
// password is ever an argument.
func pgEnv(dsn string) []string {
	u, err := url.Parse(dsn)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") {
		return nil
	}
	env := []string{"PGHOST=" + u.Hostname(), "PGDATABASE=" + strings.TrimPrefix(u.Path, "/")}
	if p := u.Port(); p != "" {
		env = append(env, "PGPORT="+p)
	}
	if u.User != nil {
		env = append(env, "PGUSER="+u.User.Username())
		if pw, ok := u.User.Password(); ok {
			env = append(env, "PGPASSWORD="+pw)
		}
	}
	if mode := u.Query().Get("sslmode"); mode != "" {
		env = append(env, "PGSSLMODE="+mode)
	}
	return env
}

func pgDatabase(dsn string) string {
	u, err := url.Parse(dsn)
	if err != nil {
		return ""
	}
	return strings.TrimPrefix(u.Path, "/")
}
