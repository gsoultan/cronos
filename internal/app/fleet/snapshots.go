// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Snapshots builds what a worker is sent for one organization.

package fleet

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/gsoultan/cronos/internal/app/vault"
	"github.com/gsoultan/cronos/internal/core/worker"
)

// ErrNotServed is a worker asking for an organization it does not serve.
var ErrNotServed = errors.New("fleet: this worker does not serve that organization")

// ErrProtocol is a worker speaking a snapshot protocol this platform does not.
var ErrProtocol = errors.New("fleet: unsupported worker protocol")

// Snapshots builds snapshots for workers.
type Snapshots struct {
	from   Exporter
	sealer vault.Sealer
	// root is what each organization's worker keys are derived from.
	root []byte
}

// NewSnapshots wires the builder. sealer opens stored secrets; nil means the
// platform stores none, and none are sent.
func NewSnapshots(from Exporter, sealer vault.Sealer) *Snapshots {
	return &Snapshots{from: from, sealer: sealer}
}

/*
WithKeys derives each organization's worker keys from root: the same keys on
every worker that serves it, and different for every organization.

Derived rather than stored so there is nothing more to keep or back up, and
one-way, so a worker holding Mulford's keys learns nothing of root, of
Impack's, or of the platform's own.
*/
func (s *Snapshots) WithKeys(root []byte) *Snapshots { s.root = root; return s }

func (s *Snapshots) keysOf(org string) *worker.OrgKeys {
	if len(s.root) == 0 {
		return nil
	}
	derive := func(use string) string {
		mac := hmac.New(sha256.New, s.root)
		mac.Write([]byte("cronos worker " + use + " key\x00" + org))
		return hex.EncodeToString(mac.Sum(nil))
	}
	return &worker.OrgKeys{Signing: derive("session"), Embed: derive("embed")}
}

/*
For is what worker w is sent for org.

The projects come from what the platform says w serves, never from the
request: a worker that asks for an organization it does not serve is refused,
and one that serves one project of an organization is sent that project alone.
*/
func (s *Snapshots) For(ctx context.Context, w worker.Worker, org string, protocol int) (worker.Snapshot, error) {
	if protocol < worker.OldestProtocol || protocol > worker.Protocol {
		return worker.Snapshot{}, fmt.Errorf("%w: %d, this platform serves %d to %d",
			ErrProtocol, protocol, worker.OldestProtocol, worker.Protocol)
	}
	projects := projectsOf(w, org)
	if len(projects) == 0 {
		return worker.Snapshot{}, ErrNotServed
	}
	tables, sealed, err := s.from.Export(ctx, org, projects)
	if err != nil {
		return worker.Snapshot{}, err
	}
	for _, rows := range tables {
		ordered(rows)
	}
	snap := worker.Snapshot{Protocol: worker.Protocol, Org: org, Projects: projects,
		Tables: tables, Secrets: s.open(sealed), Keys: s.keysOf(org)}
	snap.Digest, err = digest(snap)
	return snap, err
}

// open turns sealed secrets into values for transfer. One that will not open
// is left out rather than failing the sync: it is a secret the platform itself
// cannot use either, and it is named in the platform's log by vault already.
func (s *Snapshots) open(sealed []vault.Stored) []worker.Secret {
	out := []worker.Secret{}
	if s.sealer == nil {
		return out
	}
	for _, st := range sealed {
		v, err := s.sealer.Open(st.Sealed, st.Org, st.Project, st.Name)
		if err != nil {
			continue
		}
		out = append(out, worker.Secret{Project: st.Project, Name: st.Name, Value: v, UpdatedBy: st.UpdatedBy})
	}
	return out
}

// ordered sorts rows by their encoding, so a database that returns them in
// another order does not make an unchanged organization look changed.
func ordered(rows []worker.Row) {
	slices.SortFunc(rows, func(a, b worker.Row) int {
		ra, _ := json.Marshal(a)
		rb, _ := json.Marshal(b)
		return strings.Compare(string(ra), string(rb))
	})
}

func projectsOf(w worker.Worker, org string) []string {
	var out []string
	for _, sv := range w.Serves {
		if sv.Org == org && !slices.Contains(out, sv.Project) {
			out = append(out, sv.Project)
		}
	}
	slices.Sort(out)
	return out
}

// digest names the content. JSON of maps is key-sorted, so the same rows
// always give the same digest.
func digest(s worker.Snapshot) (string, error) {
	s.Digest = ""
	raw, err := json.Marshal(s)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}
