// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for seal.go.

package publish_test

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"testing"

	codec "github.com/gsoultan/cronos/internal/adapter/codec/yaml"
	sqlstore "github.com/gsoultan/cronos/internal/adapter/store/sql"
	"github.com/gsoultan/cronos/internal/app/publish"
	"github.com/gsoultan/cronos/internal/app/vault"
	"github.com/gsoultan/cronos/internal/core/definition"
	"github.com/gsoultan/cronos/internal/platform/secret"

	_ "modernc.org/sqlite"
)

const inline = `apiVersion: cronos.dev/v1
kind: DataSource
metadata:
  name: warehouse
  title: The warehouse
spec:
  driver: postgres
  # read-only account, provisioned by the DBA
  dsn: postgres://report:hunter2@db:5432/wh?sslmode=require
`

var sealedDB int

// sealing is a publish service over a SQL store, with the project's vault
// sealing under a real key.
func sealing(t *testing.T) (*publish.Service, *sqlstore.Store, *vault.Service, *sql.DB) {
	t.Helper()
	sealedDB++
	db, err := sql.Open("sqlite", fmt.Sprintf("file:seal-%s-%d?mode=memory&cache=shared", t.Name(), sealedDB))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	store := sqlstore.New(db, sqlstore.Question)
	if err := store.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	sealer, err := secret.NewSealer([]byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatal(err)
	}
	keep := vault.New(store, sealer, func() (string, string) { return "o1", "p1" }, nil).
		WithCache(vault.NewCache(0, 16))
	return publish.New(store, nil).WithKeeper(keep), store, keep, db
}

/*
A password written into a connection string is not what the store keeps.

Root cause of what this fixes: publish stored the document as it arrived, so a
DSN with a literal user and password was in cronos_definitions, in every row of
its history, and in the GET an editor makes — in the clear.
*/
func TestAnInlinePasswordIsSealedNotStored(t *testing.T) {
	svc, store, keep, db := sealing(t)
	if _, err := svc.Publish(context.Background(), []byte(inline), admin()); err != nil {
		t.Fatal(err)
	}

	for _, table := range []string{"cronos_definitions", "cronos_definition_versions", "cronos_secrets"} {
		var n int
		q := "SELECT COUNT(*) FROM " + table + " WHERE CAST(body AS TEXT) LIKE '%hunter2%' OR CAST(body AS TEXT) LIKE '%report:%'"
		if table == "cronos_secrets" {
			q = "SELECT COUNT(*) FROM cronos_secrets WHERE CAST(sealed AS TEXT) LIKE '%hunter2%'"
		}
		if err := db.QueryRow(q).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Errorf("%s holds the credential in the clear", table)
		}
	}

	raw, err := store.Get(context.Background(), admin(), "DataSource", "warehouse")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(raw, []byte("# read-only account")) || !bytes.Contains(raw, []byte("title: The warehouse")) {
		t.Errorf("the rest of the document was not kept as written:\n%s", raw)
	}
	src, err := codec.Loader{}.DataSource(raw)
	if err != nil {
		t.Fatal(err)
	}
	dsn, err := secret.Resolve(src.DSN, keep)
	if err != nil || dsn != "postgres://report:hunter2@db:5432/wh?sslmode=require" {
		t.Errorf("resolves to %q, %v", dsn, err)
	}
}

// Nowhere sealed to put it is a refusal naming the way forward, not plaintext
// in the store, and the message carries no part of the credential.
func TestAnInlinePasswordWithNowhereToSealItIsRefused(t *testing.T) {
	svc, _, _ := setup(t)
	_, err := svc.Publish(context.Background(), []byte(inline), admin())
	if !errors.Is(err, definition.ErrInvalid) || !strings.Contains(err.Error(), "CRONOS_SECRETS_KEY") {
		t.Fatalf("got %v", err)
	}
	if strings.Contains(err.Error(), "hunter2") || strings.Contains(err.Error(), "report") {
		t.Errorf("the refusal quotes the credential: %v", err)
	}
}

// A store written before publishing sealed: the startup pass lifts the current
// definition and takes the credential out of every earlier version too.
func TestAStoreWrittenInTheClearIsSealedAtStartup(t *testing.T) {
	svc, store, keep, db := sealing(t)
	ctx := context.Background()
	older := strings.Replace(inline, "hunter2", "old-pass", 1)
	for _, doc := range []string{older, inline} {
		if _, err := store.Put(ctx, admin(), "DataSource", "warehouse", []byte(doc)); err != nil {
			t.Fatal(err)
		}
	}

	sealed, clear, err := svc.SealStored(ctx, admin())
	if err != nil || len(sealed) != 1 || len(clear) != 0 {
		t.Fatalf("sealed %v, clear %v, %v", sealed, clear, err)
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM cronos_definition_versions
		WHERE CAST(body AS TEXT) LIKE '%old-pass%' OR CAST(body AS TEXT) LIKE '%hunter2%' OR CAST(body AS TEXT) LIKE '%report:%'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Errorf("%d versions still hold a password", n)
	}
	if v, ok := keep.Secret("warehouse_password"); !ok || v != "hunter2" {
		t.Errorf("the vault holds %q for the current password", v)
	}

	// And again is nothing: a restart does not publish another version.
	if sealed, _, err := svc.SealStored(ctx, admin()); err != nil || len(sealed) != 0 {
		t.Errorf("a second pass sealed %v, %v", sealed, err)
	}
}
