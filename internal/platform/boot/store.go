// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Chooses and tunes the store where published definitions live.

package boot

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"strings"

	"github.com/gsoultan/cronos/internal/adapter/driver/registry"
	"github.com/gsoultan/cronos/internal/adapter/store/file"
	sqlstore "github.com/gsoultan/cronos/internal/adapter/store/sql"
	"github.com/gsoultan/cronos/internal/app/publish"
	"github.com/gsoultan/cronos/internal/platform/config"
)

// definitionStore chooses where published definitions live.
//
// A directory by default, because a definitions repository is a git repository
// and a publish is a commit somebody can review. A database when one is
// configured, because that is what makes management multi-tenant: the file
// store holds one project and says so rather than serving it to whoever asks.
func definitionStore(ctx context.Context, cfg config.Server, repo *file.Repository,
	log *slog.Logger) (publish.Store, *sqlstore.Store, func() error, error) {

	if cfg.StoreDSN == "" {
		// No database, no run history. Said at startup rather than discovered
		// by an auditor asking a question nothing can answer.
		log.Info("definition store", "kind", "files", "dir", cfg.Definitions,
			"project", cfg.Org+"/"+cfg.Project, "history", false)
		return file.NewWriter(cfg.Definitions, cfg.Org, cfg.Project, repo),
			nil, func() error { return nil }, nil
	}

	// The same mapping a datasource uses, so the store reads Postgres (and
	// MySQL) through caduceus too, and an operator writing "postgres" never has
	// to know which name the driver registered under.
	db, err := sql.Open(registry.SQLDriver(cfg.StoreDriver), waitable(cfg.StoreDriver, cfg.StoreDSN))
	if err != nil {
		return nil, nil, nil, err
	}
	mark, err := placeholders(cfg.StoreDriver)
	if err != nil {
		db.Close()
		return nil, nil, nil, err
	}

	if err := tune(ctx, db, cfg.StoreDriver); err != nil {
		db.Close()
		return nil, nil, nil, err
	}

	store := sqlstore.New(db, mark).ForDriver(cfg.StoreDriver)
	backupBeforeMigrating(ctx, cfg, db, store, log)
	before, _ := store.SchemaVersion(ctx)
	if brokenOnPurpose != "" {
		db.Close()
		return nil, nil, nil, fmt.Errorf("definition store: %s", brokenOnPurpose)
	}
	if err := store.Migrate(ctx); err != nil {
		db.Close()
		return nil, nil, nil, fmt.Errorf("definition store: %w", err)
	}
	if at, err := store.SchemaVersion(ctx); err == nil && at != before && before != 0 {
		schemaMoved.Store(true)
	}
	log.Info("definition store", "kind", "database", "driver", cfg.StoreDriver, "history", true)
	return store, store, db.Close, nil
}

// placeholders says how the driver marks a bind argument.
//
// Chosen rather than sniffed: a caller already decided which database this is
// in order to open it, and guessing would be a second place for that decision
// to be made differently.
func placeholders(driver string) (func(int) string, error) {
	switch driver {
	case "postgres", "pgx":
		return sqlstore.Dollar, nil
	case "sqlite", "mysql":
		return sqlstore.Question, nil
	}
	return nil, fmt.Errorf("definition store: no placeholder style for driver %q", driver)
}

// tune applies the settings a driver needs to survive a burst.
//
// SQLite has one writer, and a burst has eight: without a busy timeout the
// concurrent delivery records fail immediately with SQLITE_BUSY, which is how
// a run came back saying it delivered to three customers and recorded none of
// them. WAL lets the listing endpoint read while those writes are happening.
//
// Postgres needs none of this and is left alone; guessing at pool sizes for
// somebody else's database is how a reporting tool becomes the reason their
// connection limit is reached.
func tune(ctx context.Context, db *sql.DB, driver string) error {
	if driver != "sqlite" {
		return nil
	}
	// journal_mode is a property of the file and survives the connection that
	// set it, so this one is still worth executing once. The rest are not, and
	// live in the DSN — see waitable.
	if _, err := db.ExecContext(ctx, "PRAGMA journal_mode = WAL"); err != nil {
		return fmt.Errorf("definition store: journal_mode: %w", err)
	}
	return nil
}

/*
waitable makes a SQLite connection wait for a lock rather than refuse.

A pragma is per-connection, and database/sql hands out a pool of them. Running
`PRAGMA busy_timeout` once sets it on whichever connection happened to serve
that statement and leaves every other one at the default, which is zero: the
first concurrent write returns SQLITE_BUSY immediately.

That is not a theoretical race. A burst delivers to its recipients in parallel
and records each one as it lands, and the symptom was a run reporting three
delivered with two rows to show for it — the third having been written to a
customer and lost from the audit, with an error line in a log nobody reads.

Postgres needs none of this and is left alone.
*/
func waitable(driver, dsn string) string {
	if driver != "sqlite" {
		return dsn
	}
	if strings.Contains(dsn, "busy_timeout") {
		return dsn // an operator who set it meant it
	}
	sep := "?"
	if strings.Contains(dsn, "?") {
		sep = "&"
	}
	// Five seconds. Long enough that a burst's writes queue rather than fail,
	// short enough that a genuinely stuck lock is an error rather than a hang.
	return dsn + sep + "_pragma=busy_timeout(5000)&_pragma=synchronous(NORMAL)"
}

// OpenRecords opens and migrates a records store the way cronosd does, for a
// process that keeps one without serving it: a worker applying snapshots to
// the store its organization's cronosd reads.
func OpenRecords(ctx context.Context, driver, dsn string) (*sqlstore.Store, func() error, error) {
	db, err := sql.Open(registry.SQLDriver(driver), waitable(driver, dsn))
	if err != nil {
		return nil, nil, err
	}
	mark, err := placeholders(driver)
	if err == nil {
		err = tune(ctx, db, driver)
	}
	store := sqlstore.New(db, mark).ForDriver(driver)
	if err == nil {
		err = store.Migrate(ctx)
	}
	if err != nil {
		db.Close()
		return nil, nil, fmt.Errorf("records store: %w", err)
	}
	return store, db.Close, nil
}
