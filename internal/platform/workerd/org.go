// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// org is one organization this worker serves: its copy, its keys and its
// process.

package workerd

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	sqlstore "github.com/gsoultan/cronos/internal/adapter/store/sql"
	"github.com/gsoultan/cronos/internal/app/vault"
	"github.com/gsoultan/cronos/internal/core/worker"
	"github.com/gsoultan/cronos/internal/platform/boot"
	"github.com/gsoultan/cronos/internal/platform/secret"
)

// org is one organization on this worker.
type org struct {
	name     string
	dir      string
	keys     orgKeys
	store    *sqlstore.Store
	close    func() error
	sealer   *secret.Sealer
	projects []string
	// digest is the snapshot applied; definitions the digest of its
	// definitions alone, which decides whether the process must reload.
	digest, definitions string
}

// openOrg opens, or creates, an organization's folder and store.
func openOrg(ctx context.Context, root, name string) (*org, error) {
	dir := filepath.Join(root, "orgs", name)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	keys, err := keysIn(dir)
	if err != nil {
		return nil, err
	}
	sealer, err := secret.NewSealer([]byte(keys.Secrets))
	if err != nil {
		return nil, err
	}
	store, closer, err := boot.OpenRecords(ctx, "sqlite", "file:"+filepath.Join(dir, "store.db"))
	if err != nil {
		return nil, err
	}
	return &org{name: name, dir: dir, keys: keys, store: store, close: closer, sealer: sealer}, nil
}

// apply makes the local copy the snapshot, and says whether the definitions
// changed.
func (o *org) apply(ctx context.Context, snap worker.Snapshot) (bool, error) {
	if snap.Org != o.name {
		return false, fmt.Errorf("a snapshot of %q sent for %q", snap.Org, o.name)
	}
	if err := o.store.Replace(ctx, snap.Tables); err != nil {
		return false, err
	}
	if err := o.secrets(ctx, snap); err != nil {
		return false, err
	}
	rekeyed, err := o.rekey(snap.Keys)
	if err != nil {
		return false, err
	}
	for _, p := range snap.Projects {
		if err := os.MkdirAll(filepath.Join(o.dir, "definitions", o.name, p), 0o700); err != nil {
			return false, err
		}
	}
	defs := digestOf(snap.Tables[worker.DefinitionsTable])
	changed := rekeyed || defs != o.definitions || !same(o.projects, snap.Projects)
	o.digest, o.definitions, o.projects = snap.Digest, defs, snap.Projects
	return changed, nil
}

// secrets seals each value under this organization's own key and removes
// those the platform no longer has.
func (o *org) secrets(ctx context.Context, snap worker.Snapshot) error {
	keep := map[string]bool{}
	for _, s := range snap.Secrets {
		keep[s.Project+"/"+s.Name] = true
		if o.holds(ctx, s) {
			continue
		}
		if err := o.store.PutSecret(ctx, vault.Stored{
			Org: o.name, Project: s.Project, Name: s.Name,
			Sealed:    o.sealer.Seal(s.Value, o.name, s.Project, s.Name),
			UpdatedAt: time.Now(), UpdatedBy: s.UpdatedBy,
		}); err != nil {
			return err
		}
	}
	for _, p := range snap.Projects {
		have, err := o.store.SecretsOf(ctx, o.name, p)
		if err != nil {
			return err
		}
		for _, st := range have {
			if !keep[p+"/"+st.Name] {
				if _, err := o.store.DeleteSecret(ctx, o.name, p, st.Name); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// holds says whether the local copy already has this value. Rewriting an
// unchanged secret would tell the process it changed, and every source reading
// it would reconnect on every sync.
func (o *org) holds(ctx context.Context, s worker.Secret) bool {
	sealed, ok, err := o.store.Sealed(ctx, o.name, s.Project, s.Name)
	if err != nil || !ok {
		return false
	}
	v, err := o.sealer.Open(sealed, o.name, s.Project, s.Name)
	return err == nil && v == s.Value
}

func digestOf(rows []worker.Row) string {
	raw, _ := json.Marshal(rows)
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func same(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
