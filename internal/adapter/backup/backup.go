// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Takes and restores a backup of the cronos store.

/*
Package backup copies the cronos store to a file, and back.

A schema change is the one step of an update a restart cannot undo: migrations
are forward-only, and an older cronos refuses a database a newer one has
changed. So the store is copied before every schema change, and the copy is
what "go back" means once the change has been made.

SQLite is copied by SQLite itself, VACUUM INTO, which is a consistent copy of
a live database. Postgres is copied by pg_dump, in its custom format, because
that is the dump every Postgres operator already knows how to read, check and
restore by hand; writing our own would be a format only cronos could open, on
the day cronos is the thing that is broken. Other store drivers are refused by
name rather than half-supported.

Only cronos's own tables: the store may share a database with something else,
and a backup that restored somebody else's tables to last Tuesday would be a
different incident.
*/
package backup

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Keep is how long backups are kept before Prune removes them.
const Keep = 30 * 24 * time.Hour

// prefix names every file this package writes, so Prune touches nothing else.
const prefix = "cronos-backup-"

// Store copies one database.
type Store struct {
	driver, dsn, dir string
	db               *sql.DB
	now              func() time.Time
}

// File is one backup.
type File struct {
	Path string    `json:"path"`
	Size int64     `json:"size"`
	At   time.Time `json:"at"`
}

// New backs up the database at dsn, open as db, into dir.
func New(driver, dsn, dir string, db *sql.DB) *Store {
	return &Store{driver: driver, dsn: dsn, dir: dir, db: db, now: time.Now}
}

// ErrUnsupported is a store driver this package cannot copy.
var ErrUnsupported = errors.New("backup: cronos backs up SQLite and Postgres stores; back this one up yourself")

// Ready says whether a backup could be taken now, without taking one: the
// tool exists and the directory is writable.
func (s *Store) Ready() error {
	switch s.driver {
	case "sqlite":
	case "postgres", "pgx":
		if _, err := exec.LookPath("pg_dump"); err != nil {
			return errors.New("backup: pg_dump is not installed on this server " +
				"(the postgresql-client package); a Postgres store cannot be backed up without it")
		}
	default:
		return ErrUnsupported
	}
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return fmt.Errorf("backup: cannot write to %s: %w", s.dir, err)
	}
	probe, err := os.CreateTemp(s.dir, ".probe-")
	if err != nil {
		return fmt.Errorf("backup: cannot write to %s: %w", s.dir, err)
	}
	probe.Close()
	return os.Remove(probe.Name())
}

// Take writes a backup, labelled (e.g. "before-v2.2.0"), and returns it.
func (s *Store) Take(ctx context.Context, label string) (File, error) {
	if err := s.Ready(); err != nil {
		return File{}, err
	}
	at := s.now().UTC()
	name := prefix + at.Format("2006-01-02-150405") + "-" + clean(label)
	var path string
	var err error
	switch s.driver {
	case "sqlite":
		path = filepath.Join(s.dir, name+".db")
		_, err = s.db.ExecContext(ctx, "VACUUM INTO ?", path)
	default:
		path = filepath.Join(s.dir, name+".dump")
		err = s.pgDump(ctx, path)
	}
	if err != nil {
		_ = os.Remove(path)
		return File{}, fmt.Errorf("backup: %w", err)
	}
	_ = os.Chmod(path, 0o600)
	info, err := os.Stat(path)
	if err != nil {
		return File{}, err
	}
	return File{Path: path, Size: info.Size(), At: at}, nil
}

// pgDump runs pg_dump for cronos's tables only. The DSN goes in the
// environment rather than the arguments, where any user could read the
// password from the process list.
func (s *Store) pgDump(ctx context.Context, path string) error {
	cmd := exec.CommandContext(ctx, "pg_dump", "--format=custom", "--no-owner",
		"--table=cronos_*", "--file="+path)
	cmd.Env = append(os.Environ(), pgEnv(s.dsn)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("pg_dump: %v: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// List is the backups in the directory, newest first.
func (s *Store) List() ([]File, error) {
	entries, err := os.ReadDir(s.dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []File
	for _, e := range entries {
		info, err := e.Info()
		if err != nil || e.IsDir() || !strings.HasPrefix(e.Name(), prefix) {
			continue
		}
		out = append(out, File{Path: filepath.Join(s.dir, e.Name()), Size: info.Size(), At: info.ModTime()})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].At.After(out[j].At) })
	return out, nil
}

// Prune removes backups older than keep, always leaving the newest.
func (s *Store) Prune(keep time.Duration) error {
	all, err := s.List()
	if err != nil {
		return err
	}
	for i, f := range all {
		if i > 0 && s.now().Sub(f.At) > keep {
			if err := os.Remove(f.Path); err != nil {
				return err
			}
		}
	}
	return nil
}

func clean(label string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '.' || r == '-' {
			return r
		}
		return '-'
	}, label)
}
