// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Update is where newer releases come from and whose signature they carry.

package config

import (
	"os"
	"strings"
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
}

// Off says the deployment never checks.
func (u Update) Off() bool { return strings.EqualFold(u.Feed, "off") }

func updateFrom() Update {
	u := Update{Feed: strings.TrimSpace(os.Getenv("CRONOS_UPDATE_FEED"))}
	key := os.Getenv("CRONOS_UPDATE_KEY")
	switch {
	case key == "":
	case strings.Contains(key, "-----BEGIN"):
		u.Key = []byte(key)
	default:
		// A path. Read at load so a typo stops the server at startup, like
		// every other configuration mistake, rather than at the first check.
		if b, err := os.ReadFile(key); err == nil {
			u.Key = b
		} else {
			u.Key = []byte("unreadable: " + key)
		}
	}
	return u
}
