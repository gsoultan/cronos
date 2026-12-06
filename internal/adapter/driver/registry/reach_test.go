// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for reach.go: a source only a worker reaches, from both ends.

package registry_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/gsoultan/cronos/internal/adapter/driver/registry"
	"github.com/gsoultan/cronos/internal/app/run"
	"github.com/gsoultan/cronos/internal/core/definition"
	"github.com/gsoultan/cronos/internal/core/query"
)

// asked is a worker that records what the platform sent it.
type asked struct {
	sql    string
	probed bool
}

func (a *asked) Execute(_ context.Context, p query.Plan) (run.Rows, error) {
	a.sql = p.SQL()
	return nil, errors.New("answered elsewhere")
}

func (a *asked) Probe(context.Context) (time.Duration, error) {
	a.probed = true
	return time.Millisecond, nil
}

func pinned(path string) definition.DataSource {
	def := source("mulford-erp", path)
	def.Worker = "aws-jakarta"
	return def
}

func TestThePlatformAsksTheWorkerForASourceOnlyItReaches(t *testing.T) {
	far := &asked{}
	reg, _ := registry.New([]definition.DataSource{pinned("/nowhere/the/platform/can/see.db")}, nil, quiet(),
		registry.Reaching("", func(definition.DataSource) registry.Remote { return far }))
	defer reg.Close()

	engine, err := reg.Engine(context.Background(), dataset("sales", "mulford-erp"))
	if err != nil {
		t.Fatal(err)
	}
	plan, err := engine.Builder.Build(dataset("sales", "mulford-erp"), nil, member())
	if err != nil {
		t.Fatal(err)
	}
	engine.Executor.Execute(context.Background(), plan)
	if far.sql == "" {
		t.Fatal("the compiled statement did not reach the worker")
	}
	if _, err := reg.Probe(context.Background(), "mulford-erp"); err != nil || !far.probed {
		t.Fatalf("Test did not ask the worker: %v", err)
	}
	if _, ok := reg.DB("mulford-erp"); ok {
		t.Fatal("the platform opened a connection to a source it cannot reach")
	}
}

func TestTheWorkerAnswersOnlyForItsOwnSources(t *testing.T) {
	path := seed(t, "erp", "MULFORD", 3)
	other := source("elsewhere", seed(t, "other", "OTHER", 1))
	other.Worker = "on-prem"
	reg, _ := registry.New([]definition.DataSource{pinned(path), source("plain", path), other}, nil, quiet(),
		registry.Reaching("aws-jakarta", nil))
	defer reg.Close()

	rows, err := reg.Answer(context.Background(), "mulford-erp", "SELECT count(*) FROM rows_", nil)
	if err != nil {
		t.Fatal(err)
	}
	var n any
	rows.Next()
	rows.Scan(&n)
	rows.Close()
	if n != int64(3) {
		t.Fatalf("answered %v", n)
	}
	for _, name := range []string{"plain", "elsewhere", "nobody"} {
		if _, err := reg.Answer(context.Background(), name, "SELECT 1", nil); err == nil {
			t.Fatalf("the worker ran a statement against %q for the platform", name)
		}
	}
	if !errors.Is(reg.Unavailable()[0], registry.ErrUnreachable) {
		t.Fatalf("another worker's source: %v", reg.Unavailable())
	}
}

func TestASourceReachedThroughAWorkerIsNotJoined(t *testing.T) {
	path := seed(t, "local", "LOCAL", 1)
	reg, _ := registry.New([]definition.DataSource{pinned("/far.db"), source("local", path)}, nil, quiet(),
		registry.Reaching("", func(definition.DataSource) registry.Remote { return &asked{} }))
	defer reg.Close()
	ds := dataset("both", "mulford-erp")
	ds.Sources = append(ds.Sources, definition.SourceRef{Ref: "local"})
	if _, err := reg.Engine(context.Background(), ds); !errors.Is(err, registry.ErrRelayedJoin) {
		t.Fatalf("joined across a worker: %v", err)
	}
}
