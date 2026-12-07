// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests that a backup taken before a change puts the store back as it was.

package backup

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	_ "github.com/gsoultan/caduceus/stdlib"
	_ "modernc.org/sqlite"
)

func count(t *testing.T, db *sql.DB, table string) int {
	t.Helper()
	var n int
	if err := db.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestASQLiteBackupRestoresTheStoreAsItWas(t *testing.T) {
	dir := t.TempDir()
	dsn := "file:" + filepath.Join(dir, "store.db")
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = db.Exec("CREATE TABLE cronos_things (id TEXT)")
	_, _ = db.Exec("INSERT INTO cronos_things VALUES ('before')")

	s := New("sqlite", dsn, filepath.Join(dir, "backups"), db)
	f, err := s.Take(context.Background(), "before-v2.2.0")
	if err != nil {
		t.Fatal(err)
	}
	if info, _ := os.Stat(f.Path); info.Mode().Perm() != 0o600 {
		t.Errorf("backup is %v, want 0600: it holds password hashes", info.Mode().Perm())
	}

	_, _ = db.Exec("INSERT INTO cronos_things VALUES ('after')")
	db.Close()
	if err := s.Restore(context.Background(), f.Path); err != nil {
		t.Fatal(err)
	}
	db, _ = sql.Open("sqlite", dsn)
	defer db.Close()
	if n := count(t, db, "cronos_things"); n != 1 {
		t.Fatalf("%d rows after restoring, want the one from before", n)
	}
	if _, err := os.Stat(filepath.Join(dir, "store.db.before-restore")); err != nil {
		t.Error("the file restored over was not kept")
	}
}

func TestPruneKeepsTheNewestWhateverItsAge(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{"cronos-backup-a.db", "cronos-backup-b.db", "unrelated.db"} {
		_ = os.WriteFile(filepath.Join(dir, n), []byte("x"), 0o600)
	}
	old := time.Now().Add(-60 * 24 * time.Hour)
	_ = os.Chtimes(filepath.Join(dir, "cronos-backup-a.db"), old, old)
	_ = os.Chtimes(filepath.Join(dir, "cronos-backup-b.db"), old.Add(time.Hour), old.Add(time.Hour))
	_ = os.Chtimes(filepath.Join(dir, "unrelated.db"), old, old)
	if err := New("sqlite", "", dir, nil).Prune(Keep); err != nil {
		t.Fatal(err)
	}
	for n, want := range map[string]bool{"cronos-backup-a.db": false, "cronos-backup-b.db": true, "unrelated.db": true} {
		if _, err := os.Stat(filepath.Join(dir, n)); (err == nil) != want {
			t.Errorf("%s kept=%v, want %v", n, err == nil, want)
		}
	}
}

// Against a real Postgres, where pg_dump and pg_restore do the work: the
// update added a table the backup does not have, and a restore leaves no trace
// of it, while a table that is not cronos's is not touched.
func TestAPostgresRestoreRemovesWhatTheUpdateAdded(t *testing.T) {
	dsn := os.Getenv("CRONOS_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("set CRONOS_POSTGRES_DSN to run against a real Postgres")
	}
	db, err := sql.Open("caduceus", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, q := range []string{"DROP TABLE IF EXISTS cronos_b1, cronos_b2, theirs",
		"CREATE TABLE cronos_b1 (id TEXT)", "INSERT INTO cronos_b1 VALUES ('before')",
		"CREATE TABLE theirs (id TEXT)"} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	s := New("postgres", dsn, t.TempDir(), db)
	f, err := s.Take(context.Background(), "test")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = db.Exec("INSERT INTO cronos_b1 VALUES ('after')")
	_, _ = db.Exec("CREATE TABLE cronos_b2 (id TEXT)")
	_, _ = db.Exec("INSERT INTO theirs VALUES ('keep')")
	if err := s.Restore(context.Background(), f.Path); err != nil {
		t.Fatal(err)
	}
	if n := count(t, db, "cronos_b1"); n != 1 {
		t.Errorf("cronos_b1 has %d rows, want 1", n)
	}
	var exists bool
	_ = db.QueryRow("SELECT to_regclass('cronos_b2') IS NOT NULL").Scan(&exists)
	if exists {
		t.Error("the table the update added survived the restore")
	}
	if n := count(t, db, "theirs"); n != 1 {
		t.Error("a table that is not cronos's was touched")
	}
	_, _ = db.Exec("DROP TABLE IF EXISTS cronos_b1, cronos_b2, theirs")
}
