// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Update is where newer releases come from and whose signature they carry.

package config

import (
	"os"
	"path/filepath"
	"strings"
	"time"
)

/*
Update configures Platform › Updates.

Feed is a URL that answers GitHub's release list (empty: GitHub itself), or
"off" for a deployment that should never look. Key is a PEM public key, or the
path of a file holding one, for a mirror that re-signs releases with its own
key; empty trusts the release workflow's keyless signature and nothing else.
*/
type Update struct {
	Feed string
	Key  []byte
	// State is where this server keeps what it writes for itself: staged
	// releases and backups. CRONOS_STATE_DIR, else the directory the
	// configuration file lives in — /var/lib/cronos for a package install,
	// which is the unit's StateDirectory and the one place it may write.
	State string
	// Backups is where a backup goes: CRONOS_BACKUP_DIR, else State/backups.
	Backups string
	// Probation is how long a server must stay up on a new release before
	// the next one is moved: CRONOS_UPDATE_PROBATION, else two minutes.
	Probation time.Duration
}

// Off says the deployment never checks.
func (u Update) Off() bool { return strings.EqualFold(u.Feed, "off") }

// StateDir is Update.State, for a caller that runs before the configuration
// is loaded — or because it could not be.
func StateDir() string { return env("CRONOS_STATE_DIR", filepath.Dir(Path())) }

func updateFrom() Update {
	u := Update{Feed: strings.TrimSpace(os.Getenv("CRONOS_UPDATE_FEED")), State: StateDir()}
	u.Backups = env("CRONOS_BACKUP_DIR", filepath.Join(u.State, "backups"))
	u.Probation, _ = time.ParseDuration(os.Getenv("CRONOS_UPDATE_PROBATION"))
	u.Key = UpdateKey()
	return u
}

// UpdateKey is CRONOS_UPDATE_KEY: the PEM itself, or read from the path it
// names. Read at load so a typo stops the process at startup, like every other
// configuration mistake, rather than at the first check. Shared with the
// worker, which proves the releases it installs the same way.
func UpdateKey() []byte {
	key := os.Getenv("CRONOS_UPDATE_KEY")
	switch {
	case key == "":
		return nil
	case strings.Contains(key, "-----BEGIN"):
		return []byte(key)
	}
	if b, err := os.ReadFile(key); err == nil {
		return b
	}
	return []byte("unreadable: " + key)
}
