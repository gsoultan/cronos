// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for worker.go and serve.go.

package worker_test

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/gsoultan/cronos/internal/core/worker"
)

func TestAWorkerServesOnlyWhatItLists(t *testing.T) {
	w := worker.Worker{Name: "impack-aws", Serves: []worker.Serve{
		{Org: "impack", Project: "main", Host: "dashboard.impack-pratama.com"},
		{Org: "mulford", Project: "main", Host: "dashboard.mulford.id"},
	}}
	if err := w.Validate(); err != nil {
		t.Fatal(err)
	}
	if !w.ServesProject("mulford", "main") {
		t.Fatal("a listed project is not served")
	}
	if w.ServesProject("argo", "main") || w.ServesProject("mulford", "other") {
		t.Fatal("a project nobody listed is served")
	}
}

func TestOneAddressCannotBelongToTwoProjects(t *testing.T) {
	w := worker.Worker{Name: "shared", Serves: []worker.Serve{
		{Org: "impack", Project: "main", Host: "dashboard.example.com"},
		{Org: "mulford", Project: "main", Host: "dashboard.example.com"},
	}}
	if err := w.Validate(); !errors.Is(err, worker.ErrHostTaken) {
		t.Fatalf("got %v, want ErrHostTaken: a shared address would answer "+
			"one organization's viewers with the other's data", err)
	}
}

func TestValidationRefusesWhatCannotBeServed(t *testing.T) {
	for name, w := range map[string]worker.Worker{
		"no name":      {Serves: nil},
		"spaces":       {Name: "my worker"},
		"upper":        {Name: "Impack"},
		"no project":   {Name: "w", Serves: []worker.Serve{{Org: "impack"}}},
		"bad host":     {Name: "w", Serves: []worker.Serve{{Org: "a", Project: "b", Host: "not a host"}}},
		"single label": {Name: "w", Serves: []worker.Serve{{Org: "a", Project: "b", Host: "localhost"}}},
		"listed twice": {Name: "w", Serves: []worker.Serve{{Org: "a", Project: "b"}, {Org: "a", Project: "b"}}},
	} {
		if err := w.Validate(); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestAHostIsComparedWithoutCaseOrPort(t *testing.T) {
	for in, want := range map[string]string{
		"Dashboard.Mulford.ID":     "dashboard.mulford.id",
		"dashboard.mulford.id:443": "dashboard.mulford.id",
		" dashboard.mulford.id. ":  "dashboard.mulford.id",
	} {
		if got := worker.Normal(in); got != want {
			t.Errorf("Normal(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestOnlineMeansRecentlyHeard(t *testing.T) {
	now := time.Now()
	recent, stale := now.Add(-10*time.Second), now.Add(-5*time.Minute)
	if (worker.Worker{}).IsOnline(now) {
		t.Fatal("a worker never heard from is online")
	}
	if !(worker.Worker{LastSeen: &recent}).IsOnline(now) {
		t.Fatal("heard 10s ago, offline")
	}
	if (worker.Worker{LastSeen: &stale}).IsOnline(now) {
		t.Fatal("heard 5 minutes ago, online")
	}
}

func TestSecretsCanBeToldApartAndAreNeverStoredAsIs(t *testing.T) {
	tok, key := worker.NewToken(), worker.NewKey()
	if !worker.IsToken(tok) || worker.IsKey(tok) || !worker.IsKey(key) || worker.IsToken(key) {
		t.Fatal("a token and a key can be mistaken for each other")
	}
	if worker.Hash(tok) == tok || worker.Hash(tok) == worker.Hash(worker.NewToken()) {
		t.Fatal("hash is the secret, or two secrets hash alike")
	}
}

func TestACellComesBackAsTheTypeItLeftAs(t *testing.T) {
	at := time.Date(2026, 3, 1, 6, 0, 0, 123, time.FixedZone("WIB", 7*3600))
	for _, v := range []any{nil, int64(9007199254740993), 2.5, "Mulford", []byte{0, 1, 2}, true, at} {
		got, err := worker.CellOf(v).Value()
		if err != nil {
			t.Fatalf("%v: %v", v, err)
		}
		if gt, ok := got.(time.Time); ok {
			if !gt.Equal(at) {
				t.Fatalf("time came back %v", gt)
			}
			continue
		}
		if fmt.Sprintf("%T %v", got, got) != fmt.Sprintf("%T %v", v, v) {
			t.Fatalf("%T %v came back %T %v", v, v, got, got)
		}
	}
}
