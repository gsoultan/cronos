// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests planning, moving and undoing over fakes of the databases and store.

package move_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	codec "github.com/gsoultan/cronos/internal/adapter/codec/yaml"
	"github.com/gsoultan/cronos/internal/app/move"
	"github.com/gsoultan/cronos/internal/app/publish"
	"github.com/gsoultan/cronos/internal/app/run"
	"github.com/gsoultan/cronos/internal/core/definition"
	"github.com/gsoultan/cronos/internal/core/principal"
	"github.com/gsoultan/cronos/internal/core/tables"
	"github.com/gsoultan/cronos/internal/core/translate"
)

var admin = principal.Principal{OrgID: "o", ProjectID: "p", ProjectRole: principal.ProjectAdmin}

const ordersDoc = `apiVersion: cronos.dev/v1
kind: Dataset
metadata:
  name: orders
spec:
  sources:
    - ref: shop
  query: |
    SELECT id, placed::date AS day FROM public.orders WHERE status = 'paid'
  fields:
    - {name: id, type: string, role: dimension}
    - {name: day, type: date, role: dimension}
`

type catalog struct{ datasets []definition.Dataset }

func (c catalog) DataSources() []definition.DataSource {
	return []definition.DataSource{{Name: "shop", Driver: "postgres"}, {Name: "lake", Driver: "clickhouse"},
		{Name: "files", Driver: "object-store"}}
}
func (c catalog) Datasets() []definition.Dataset { return c.datasets }
func (c catalog) Reports() []definition.Report   { return nil }

func (c catalog) Dataset(_ context.Context, name string) (definition.Dataset, error) {
	for _, d := range c.datasets {
		if d.Name == name {
			return d, nil
		}
	}
	return definition.Dataset{}, errors.New("no dataset")
}

// store is the definitions store, with history, and the publisher over it.
type store struct {
	docs     map[string][]byte
	versions map[string][]byte
	refuse   bool
}

func (s *store) Get(_ context.Context, _ principal.Principal, kind, name string) ([]byte, error) {
	return s.docs[kind+"/"+name], nil
}

func (s *store) AtVersion(_ context.Context, _ principal.Principal, _, _, version string) ([]byte, error) {
	return s.versions[version], nil
}

func (s *store) PublishIf(_ context.Context, raw []byte, _ principal.Principal, expect string) (publish.Result, error) {
	ds, err := codec.Loader{}.Dataset(raw)
	if err != nil {
		return publish.Result{}, err
	}
	key := "Dataset/" + ds.Name
	if s.refuse || publish.Version(s.docs[key]) != expect {
		return publish.Result{}, publish.ErrStale
	}
	s.docs[key], s.versions[publish.Version(raw)] = raw, raw
	return publish.Result{Kind: "Dataset", Name: ds.Name, Version: publish.Version(raw)}, nil
}

// databases holds one table in the source.
type databases struct{ copied []string }

var orders = tables.Table{Name: "orders", Key: []string{"id"}, Columns: []tables.Column{
	{Name: "id", Kind: tables.Int}, {Name: "status", Kind: tables.Text},
	{Name: "placed", Kind: tables.Timestamp}, {Name: "updated_at", Kind: tables.Timestamp}}}

func (d *databases) Describe(_ context.Context, p tables.Place) (tables.Table, error) {
	if p.Source == "shop" && p.Table == "public.orders" {
		return orders, nil
	}
	return tables.Table{}, tables.ErrNoTable
}

func (d *databases) Measure(context.Context, tables.Place, tables.Table, []string, string) (tables.Stats, error) {
	return tables.Stats{Rows: 10, Distinct: map[string]int64{"status": 2}}, nil
}

func (d *databases) Make(_ context.Context, p tables.Place, ddl []string) error {
	d.copied = append(d.copied, "made "+p.Table)
	return nil
}

func (d *databases) Copy(_ context.Context, _, to tables.Place, _ tables.Table, _ tables.Tuning) (int64, error) {
	d.copied = append(d.copied, "copied "+to.Table)
	return 10, nil
}

func service(t *testing.T) (*move.Service, *store, *databases) {
	t.Helper()
	ds, err := codec.Loader{}.Dataset([]byte(ordersDoc))
	if err != nil {
		t.Fatal(err)
	}
	c := catalog{datasets: []definition.Dataset{ds}}
	st := &store{docs: map[string][]byte{"Dataset/orders": []byte(ordersDoc)}, versions: map[string][]byte{}}
	st.versions[publish.Version([]byte(ordersDoc))] = []byte(ordersDoc)
	db := &databases{}
	return move.New(c, c, run.One{}, db, st, st).WithHistory(st), st, db
}

func TestPlanProposesTheTranslationAndTheTable(t *testing.T) {
	svc, _, _ := service(t)
	p, err := svc.Plan(context.Background(), admin, "shop", "lake")
	if err != nil {
		t.Fatal(err)
	}
	if p.ToDatabase != translate.ClickHouse || len(p.Datasets) != 1 || len(p.Tables) != 1 {
		t.Fatalf("plan %+v", p)
	}
	tp, dp := p.Tables[0], p.Datasets[0]
	if tp.Source != "public.orders" || tp.Target != "orders" || !tp.Tuning.Updates() || tp.Exists {
		t.Errorf("table %+v", tp)
	}
	if !strings.Contains(dp.Query.SQL, "FROM orders FINAL") || dp.Version == "" || !slices.Equal(dp.Tables, []string{"orders"}) {
		t.Errorf("dataset %+v", dp)
	}
}

func TestOnlyAnAdministratorMovesBetweenDatabases(t *testing.T) {
	svc, _, _ := service(t)
	editor := admin
	editor.ProjectRole = principal.ProjectEditor
	for _, c := range []struct {
		pr       principal.Principal
		from, to string
		want     error
	}{
		{editor, "shop", "lake", move.ErrForbidden},
		{admin, "shop", "shop", move.ErrSource},
		{admin, "shop", "files", move.ErrSource},
		{admin, "shop", "nowhere", move.ErrSource},
	} {
		if _, err := svc.Plan(context.Background(), c.pr, c.from, c.to); !errors.Is(err, c.want) {
			t.Errorf("%s to %s: %v, want %v", c.from, c.to, err, c.want)
		}
	}
}

func TestCopyCreatesThenWrites(t *testing.T) {
	svc, _, db := service(t)
	out, err := svc.Copy(context.Background(), admin, "shop", "lake", "public.orders", "orders",
		tables.Tuning{Key: []string{"id"}, Version: "updated_at"})
	if err != nil || !out.Created || out.Rows != 10 {
		t.Fatalf("%+v %v", out, err)
	}
	if !slices.Equal(db.copied, []string{"made orders", "copied orders"}) {
		t.Errorf("did %v", db.copied)
	}
	_, err = svc.Copy(context.Background(), admin, "shop", "lake", "public.orders", "orders",
		tables.Tuning{Indexes: []tables.Index{{Columns: []string{"id"}, Method: "gin; DROP TABLE x"}}})
	if !errors.Is(err, move.ErrRefused) {
		t.Errorf("a made-up index method: %v", err)
	}
}

func TestMoveRewritesTheDocumentAndUndoPutsItBack(t *testing.T) {
	svc, st, _ := service(t)
	ctx := context.Background()
	before := publish.Version([]byte(ordersDoc))
	if _, err := svc.Move(ctx, admin, "shop", "lake", []move.Edit{{Dataset: "orders", Version: "sha256:stale"}},
		[]string{"orders"}); !errors.Is(err, move.ErrStale) {
		t.Fatalf("a stale version: %v", err)
	}
	moved, err := svc.Move(ctx, admin, "shop", "lake", []move.Edit{{Dataset: "orders", Version: before}}, []string{"orders"})
	if err != nil || len(moved) != 1 || moved[0].Before != before {
		t.Fatalf("%+v %v", moved, err)
	}
	doc := string(st.docs["Dataset/orders"])
	if !strings.Contains(doc, "- ref: lake") || !strings.Contains(doc, "FROM orders FINAL") {
		t.Errorf("moved document:\n%s", doc)
	}
	back, err := svc.Undo(ctx, admin, moved)
	if err != nil || len(back) != 1 || string(st.docs["Dataset/orders"]) != ordersDoc {
		t.Fatalf("undo %+v %v\n%s", back, err, st.docs["Dataset/orders"])
	}
	if _, err := svc.Undo(ctx, admin, moved); !errors.Is(err, publish.ErrStale) {
		t.Errorf("a second undo: %v", err)
	}
}

func TestAFailedPublishMovesNothing(t *testing.T) {
	svc, st, _ := service(t)
	st.refuse = true
	if _, err := svc.Move(context.Background(), admin, "shop", "lake", []move.Edit{{Dataset: "orders"}}, nil); err == nil {
		t.Fatal("moved through a refusing store")
	}
	if string(st.docs["Dataset/orders"]) != ordersDoc {
		t.Error("the dataset changed")
	}
}
