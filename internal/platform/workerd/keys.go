// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// The keys one organization's process is given, made on the worker and never
// sent anywhere.

package workerd

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// orgKeys are one organization's own keys on this worker. Its secrets are
// sealed under Secrets and its viewers' sessions signed with Signing; neither
// is shared with another organization's process or with the platform.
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
