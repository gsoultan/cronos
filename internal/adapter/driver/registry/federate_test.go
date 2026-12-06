// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for federate.go.

//go:build duckdb

package registry_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gsoultan/cronos/internal/adapter/driver/registry"
	"github.com/gsoultan/cronos/internal/core/definition"
	"github.com/gsoultan/cronos/internal/core/principal"
	"github.com/gsoultan/cronos/internal/platform/secret"

	_ "github.com/marcboeker/go-duckdb/v2"
	_ "modernc.org/sqlite"
)

// lake writes a real parquet partition and returns the directory holding it.
func lake(t *testing.T, rows string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "events")
	if err := os.MkdirAll(filepath.Join(dir, "day=1"), 0o755); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("duckdb", "")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if _, err := db.ExecContext(context.Background(), fmt.Sprintf(
		`COPY (SELECT region::VARCHAR AS region, amount::DOUBLE AS amount `+
			`FROM (VALUES %s) t(region, amount)) TO '%s' (FORMAT PARQUET)`,
		rows, filepath.Join(dir, "day=1/part.parquet"))); err != nil {
		t.Fatal(err)
	}
	return dir
}

func lakeDataset(name string) definition.Dataset {
	return definition.Dataset{
		Name:    name,
		Sources: []definition.SourceRef{{Ref: "events-lake", As: "events"}},
		Query: "SELECT region, SUM(amount) AS total FROM events " +
			"GROUP BY region ORDER BY region",
		Fields: []definition.Field{
			{Name: "region", Type: "string", Role: definition.Dimension},
			{Name: "total", Type: "number", Role: definition.Measure},
		},
	}
}

/*
TestADatasetReadsAParquetLake is the whole point of the federation package.

It was unreachable: nothing imported it, so a `driver: object-store` source
resolved to ErrNoFederation in every build — including one made with the tag
the message told the operator to rebuild with. The reader worked and the
product could not call it.

So this asserts the reachable thing rather than the reader: a datasource and a
dataset as an operator would write them, through the registry that a report
goes through, ending in rows.
*/
func TestADatasetReadsAParquetLake(t *testing.T) {
	dir := lake(t, "('EU', 100.0), ('US', 25.0), ('EU', 50.0)")

	reg, err := registry.New([]definition.DataSource{{
		Name: "events-lake", Driver: "object-store", URI: dir, Format: "parquet",
	}}, nil, quiet())
	if err != nil {
		t.Fatal(err)
	}
	defer reg.Close()
	if why := reg.Unavailable(); len(why) > 0 {
		t.Fatalf("the lake would not register: %v", why)
	}

	ctx := context.Background()
	engine, err := reg.Engine(ctx, lakeDataset("events"))
	if err != nil {
		t.Fatalf("a dataset reading a lake got no engine: %v", err)
	}

	plan, err := engine.Builder.Build(lakeDataset("events"), nil, principal.Principal{})
	if err != nil {
		t.Fatalf("compiling: %v", err)
	}
	rows, err := engine.Executor.Execute(ctx, plan)
	if err != nil {
		t.Fatalf("executing: %v", err)
	}
	defer func() { _ = rows.Close() }()

	want := map[string]float64{"EU": 150, "US": 25}
	seen := 0
	for rows.Next() {
		var region string
		var total float64
		if err := rows.Scan(&region, &total); err != nil {
			t.Fatal(err)
		}
		if total != want[region] {
			t.Errorf("%s summed to %.2f, the files hold %.2f", region, total, want[region])
		}
		seen++
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if seen != len(want) {
		t.Fatalf("%d regions of %d — a mount that returns nothing looks like one "+
			"that works", seen, len(want))
	}
}

/*
TestTheFederationIsMountedOnceAndReused is why the registry keeps them.

duckdb.Open mounts everything at open and nothing per query, on the reasoning
that attaching somebody else's warehouse five thousand times during a burst is
a burst their DBA notices. That reasoning is worth nothing if the registry
opens a federation per report, which is what a cache-free implementation does.
*/
func TestTheFederationIsMountedOnceAndReused(t *testing.T) {
	dir := lake(t, "('EU', 1.0)")
	reg, err := registry.New([]definition.DataSource{{
		Name: "events-lake", Driver: "object-store", URI: dir, Format: "parquet",
	}}, nil, quiet())
	if err != nil {
		t.Fatal(err)
	}
	defer reg.Close()

	ctx := context.Background()
	first, err := reg.Engine(ctx, lakeDataset("events"))
	if err != nil {
		t.Fatal(err)
	}
	// A second dataset over the same sources, under the same names: the same
	// attachment answers both, so two reports are not two connections.
	second, err := reg.Engine(ctx, lakeDataset("events-again"))
	if err != nil {
		t.Fatal(err)
	}
	if first.Executor == nil || second.Executor == nil {
		t.Fatal("an engine came back without an executor")
	}
	// The executors are separate wrappers by design — each carries the
	// dataset's own limits. What must be shared is the thing underneath them,
	// which is the attachment.
	if n := reg.Mounted(); n != 1 {
		t.Errorf("two datasets over one lake hold %d federations, want 1", n)
	}
}

// A dataset whose source is named with a dash cannot call it that in SQL, and
// the message says what to do rather than leaving DuckDB to report a name it
// could not parse.
func TestASourceNameAQueryCannotUseIsRefusedClearly(t *testing.T) {
	dir := lake(t, "('EU', 1.0)")
	reg, err := registry.New([]definition.DataSource{{
		Name: "events-lake", Driver: "object-store", URI: dir, Format: "parquet",
	}}, nil, quiet())
	if err != nil {
		t.Fatal(err)
	}
	defer reg.Close()

	ds := lakeDataset("events")
	ds.Sources = []definition.SourceRef{{Ref: "events-lake"}} // no `as:`

	_, err = reg.Engine(context.Background(), ds)
	if !errors.Is(err, registry.ErrBadMountName) {
		t.Fatalf("got %v, want ErrBadMountName", err)
	}
	if !strings.Contains(err.Error(), "as:") {
		t.Errorf("the message should say how to fix it: %v", err)
	}
}

// A federation opened after Close would attach somebody else's warehouse with
// nothing left to release it.
func TestAQueryAfterCloseDoesNotOpenAnything(t *testing.T) {
	dir := lake(t, "('EU', 1.0)")
	reg, err := registry.New([]definition.DataSource{{
		Name: "events-lake", Driver: "object-store", URI: dir, Format: "parquet",
	}}, nil, quiet())
	if err != nil {
		t.Fatal(err)
	}
	if err := reg.Close(); err != nil {
		t.Fatal(err)
	}

	if _, err := reg.Engine(context.Background(), lakeDataset("events")); !errors.Is(err, registry.ErrClosed) {
		t.Fatalf("got %v, want ErrClosed", err)
	}
}

// The gauge behind cronos_federations_mounted. Process-wide, so it is asserted
// as a delta rather than an absolute — another test in this package may hold a
// federation open at the same time.
func TestFederationsAreCountedForTheMetric(t *testing.T) {
	before := registry.Federations()

	dir := lake(t, "('EU', 1.0)")
	reg, err := registry.New([]definition.DataSource{{
		Name: "events-lake", Driver: "object-store", URI: dir, Format: "parquet",
	}}, nil, quiet())
	if err != nil {
		t.Fatal(err)
	}
	if got := registry.Federations() - before; got != 0 {
		t.Fatalf("registering counted %d federations before anything queried", got)
	}

	if _, err := reg.Engine(context.Background(), lakeDataset("events")); err != nil {
		t.Fatal(err)
	}
	if got := registry.Federations() - before; got != 1 {
		t.Errorf("a mounted federation counted %d, want 1", got)
	}

	if err := reg.Close(); err != nil {
		t.Fatal(err)
	}
	if got := registry.Federations() - before; got != 0 {
		t.Errorf("closing left %d counted — the gauge climbs for the life of "+
			"the process and the alert it exists for never fires", got)
	}
}

/*
A join over a database whose connection string is a secret.

The single-database path resolved the reference into its pool and the federation
mounted from the definition, so DuckDB was asked to ATTACH the literal text
${secret:regions_db} — every source connected through the portal takes its
password that way, and every one of them failed the moment a dataset joined it
to anything else.
*/
func TestAJoinReadsADatabaseWhoseConnectionIsASecret(t *testing.T) {
	ctx := context.Background()
	dir := lake(t, "('EU', 100.0), ('US', 25.0), ('EU', 50.0)")

	file := filepath.Join(t.TempDir(), "regions.db")
	lite, err := sql.Open("sqlite", "file:"+file)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`CREATE TABLE regions (code TEXT, name TEXT)`,
		`INSERT INTO regions VALUES ('EU','Europe'),('US','United States')`,
	} {
		if _, err := lite.ExecContext(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	if err := lite.Close(); err != nil {
		t.Fatal(err)
	}

	reg, err := registry.New([]definition.DataSource{
		{Name: "events-lake", Driver: "object-store", URI: dir, Format: "parquet"},
		{Name: "regions", Driver: "sqlite", DSN: "${secret:regions_db}"},
	}, secret.Map{"regions_db": file}, quiet())
	if err != nil {
		t.Fatal(err)
	}
	defer reg.Close()

	ds := definition.Dataset{
		Name: "named",
		Sources: []definition.SourceRef{
			{Ref: "events-lake", As: "events"}, {Ref: "regions"},
		},
		Query: "SELECT r.name AS region, SUM(e.amount) AS total FROM events e " +
			"JOIN regions.regions r ON r.code = e.region GROUP BY r.name ORDER BY r.name",
		Fields: []definition.Field{
			{Name: "region", Type: "string", Role: definition.Dimension},
			{Name: "total", Type: "number", Role: definition.Measure},
		},
	}
	engine, err := reg.Engine(ctx, ds)
	if err != nil {
		t.Fatalf("a join over a secret-backed database got no engine: %v", err)
	}
	plan, err := engine.Builder.Build(ds, nil, principal.Principal{})
	if err != nil {
		t.Fatal(err)
	}
	rows, err := engine.Executor.Execute(ctx, plan)
	if err != nil {
		t.Fatalf("executing: %v", err)
	}
	defer func() { _ = rows.Close() }()

	got := map[string]float64{}
	for rows.Next() {
		var region string
		var total float64
		if err := rows.Scan(&region, &total); err != nil {
			t.Fatal(err)
		}
		got[region] = total
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if got["Europe"] != 150 || got["United States"] != 25 {
		t.Errorf("joined totals = %v", got)
	}
}
