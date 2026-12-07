// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// A backup of the store before any change to its schema.

package boot

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"os"

	"github.com/gsoultan/cronos/internal/adapter/backup"
	sqlstore "github.com/gsoultan/cronos/internal/adapter/store/sql"
	"github.com/gsoultan/cronos/internal/platform/config"
)

// BackupTaken is set by a server handing over to a newer build, naming the
// backup it took, so the newer build does not take a second one.
const BackupTaken = "CRONOS_UPDATE_BACKUP"

func backups(cfg config.Server, db *sql.DB) *backup.Store {
	return backup.New(cfg.StoreDriver, cfg.StoreDSN, cfg.Update.Backups, db)
}

/*
backupBeforeMigrating copies the store when this build is about to change its
schema, whichever way the build arrived: an in-app update, a package upgrade,
a new image.

Only when there is something to lose and something about to change: a fresh
database has nothing in it, and a start with no pending migration changes
nothing. A backup that cannot be taken — pg_dump missing, a directory that
cannot be written — is said loudly and does not stop the start: refusing would
turn `apt upgrade` into an outage on a host that never had pg_dump. The in-app
update is stricter and refuses to begin without it (update.Preflight).
*/
func backupBeforeMigrating(ctx context.Context, cfg config.Server, db *sql.DB,
	store *sqlstore.Store, log *slog.Logger) {

	at, err := store.SchemaVersion(ctx)
	if err != nil || at == 0 || at >= sqlstore.Wanted() {
		return
	}
	if taken := os.Getenv(BackupTaken); taken != "" {
		log.Info("schema change: backed up before the update", "backup", taken,
			"from", at, "to", sqlstore.Wanted())
		return
	}
	b := backups(cfg, db)
	f, err := b.Take(ctx, fmt.Sprintf("before-schema-%d", sqlstore.Wanted()))
	if err != nil {
		log.Warn("schema change WITHOUT a backup: take one yourself before restarting an older build",
			"from", at, "to", sqlstore.Wanted(), "err", err)
		return
	}
	log.Info("schema change: backed up first", "backup", f.Path, "bytes", f.Size,
		"from", at, "to", sqlstore.Wanted())
	if err := b.Prune(backup.Keep); err != nil {
		log.Warn("could not remove old backups", "err", err)
	}
}
