// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Command runs `cronosd backup` and `cronosd restore`.

package boot

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/gsoultan/cronos/internal/adapter/backup"
	"github.com/gsoultan/cronos/internal/adapter/driver/registry"
	"github.com/gsoultan/cronos/internal/platform/config"
)

/*
Command runs a subcommand of cronosd against the store the server would use,
read from the same environment and configuration file.

From a shell on the server, never over the web: a restore replaces every
account, definition and secret, and the only way to ask for one is to already
hold the database's credentials.
*/
func Command(args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New("no command")
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if cfg.StoreDSN == "" {
		return errors.New("this server keeps definitions in a directory, not a database: back up the directory")
	}
	db, err := sql.Open(registry.SQLDriver(cfg.StoreDriver), cfg.StoreDSN)
	if err != nil {
		return err
	}
	defer db.Close()
	b := backups(cfg, db)
	ctx := context.Background()

	switch args[0] {
	case "backup":
		f, err := b.Take(ctx, "by-hand")
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "%s\t%d bytes\n", f.Path, f.Size)
		return b.Prune(backup.Keep)
	case "restore":
		return restore(ctx, b, args[1:], out)
	}
	return fmt.Errorf("unknown command %q: cronosd backup | cronosd restore -confirm FILE", args[0])
}

func restore(ctx context.Context, b *backup.Store, args []string, out io.Writer) error {
	fs := flag.NewFlagSet("restore", flag.ContinueOnError)
	confirm := fs.Bool("confirm", false, "replace the store with the backup")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return errors.New("cronosd restore -confirm FILE")
	}
	if !*confirm {
		return errors.New("a restore replaces every account, report and secret with the backup's. " +
			"Stop every cronos server, then run it again with -confirm")
	}
	if err := b.Restore(ctx, fs.Arg(0)); err != nil {
		return err
	}
	fmt.Fprintf(out, "restored %s. Start the cronos build that took it.\n", fs.Arg(0))
	return nil
}
