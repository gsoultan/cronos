// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// The keys one organization's process is given: its secrets key made on the
// worker and never sent anywhere, its signing keys from the platform.

package workerd

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/gsoultan/cronos/internal/core/worker"
)

// orgKeys are one organization's own keys on this worker. Its secrets are
// sealed under Secrets, made here and never shared. Its viewers' sessions are
// signed with Signing, which the platform sends so that every worker serving
// the organization accepts them, and no other organization's process does.
type orgKeys struct {
	Secrets string `json:"secrets"`
	Signing string `json:"signing"`
	Embed   string `json:"embed"`
}

// keysIn reads the organization's keys, making them the first time.
func keysIn(dir string) (orgKeys, error) {
	path := filepath.Join(dir, "keys.json")
	raw, err := os.ReadFile(path)
	if err == nil {
		var k orgKeys
		return k, json.Unmarshal(raw, &k)
	}
	if !errors.Is(err, os.ErrNotExist) {
		return orgKeys{}, err
	}
	k := orgKeys{Secrets: random(), Signing: random(), Embed: random()}
	raw, _ = json.Marshal(k)
	return k, os.WriteFile(path, raw, 0o600)
}

func random() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic("workerd: no randomness: " + err.Error())
	}
	return hex.EncodeToString(b)
}

// rekey takes the signing keys the platform sent, and says whether they
// changed: the process restarts on them, and sessions signed with the old
// ones end.
func (o *org) rekey(sent *worker.OrgKeys) (bool, error) {
	if sent == nil || (sent.Signing == o.keys.Signing && sent.Embed == o.keys.Embed) {
		return false, nil
	}
	o.keys.Signing, o.keys.Embed = sent.Signing, sent.Embed
	raw, _ := json.Marshal(o.keys)
	return true, os.WriteFile(filepath.Join(o.dir, "keys.json"), raw, 0o600)
}
