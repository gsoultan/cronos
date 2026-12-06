// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for markrows.go.

package api_test

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/gsoultan/cronos/internal/adapter/api"
	yamlcodec "github.com/gsoultan/cronos/internal/adapter/codec/yaml"
	sqldriver "github.com/gsoultan/cronos/internal/adapter/driver/sql"
	"github.com/gsoultan/cronos/internal/app/run"
	"github.com/gsoultan/cronos/internal/core/query"
	"github.com/gsoultan/cronos/internal/platform/token"
)

/*
Two customers' drops behind row-level security, and a bar a customer: the rows
behind a bar are read as everything else is, so a reader who asks for the rows
behind another customer's bar — which they were never drawn — gets none.
*/
func rowsServer(t *testing.T) (http.Handler, *token.Signer) {
	t.Helper()
	db, err := sql.Open("sqlite", fmt.Sprintf("file:markrows%d?mode=memory&cache=shared", time.Now().UnixNano()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err := db.Exec(`
CREATE TABLE drops (id TEXT, customer TEXT, parcels REAL);
WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM n WHERE i < 400)
INSERT INTO drops SELECT 'd' || i, CASE WHEN i % 2 = 0 THEN 'acme' ELSE 'globex' END, 1 FROM n;`); err != nil {
		t.Fatal(err)
	}
	ds, err := yamlcodec.Loader{}.Dataset([]byte(`
apiVersion: cronos.dev/v1
kind: Dataset
metadata: {name: drops}
spec:
  sources: [{ref: warehouse}]
  query: SELECT id, customer, parcels FROM drops
  fields:
    - {name: id,       type: string,  role: dimension}
    - {name: customer, type: string,  role: dimension}
    - {name: parcels,  type: decimal, role: measure, aggregate: sum}
  rowLevelSecurity:
    - predicate: customer = {{ .scope.customer }}`))
	if err != nil {
		t.Fatal(err)
	}
	rep, err := yamlcodec.Loader{}.Report([]byte(`
apiVersion: cronos.dev/v1
kind: Report
metadata: {name: drops}
spec:
  dataset: drops
  outputs:
    - name: screen
      renderer: interactive
      layout:
        - kind: chart
          chart: bar
          title: Parcels by customer
          x: {field: customer}
          y: {field: parcels, aggregate: sum}`))
	if err != nil {
		t.Fatal(err)
	}
	runner := run.New(fixedDatasets{"drops": ds}, run.One{Only: run.Engine{
		Executor: sqldriver.NewExecutor(db), Builder: query.NewBuilder(query.SQLite{}),
	}})
	signer, err := token.NewSigner([]byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatal(err)
	}
	one := &api.One{Org: "acme-isv", ProjectID: "maps",
		Only: &api.Project{Reports: oneReport{rep}, Runner: runner}}
	return api.Routes(api.Deps{Projects: one, Signer: signer, Log: logger(&bytes.Buffer{})}), signer
}

func TestTheRowsBehindABarAreOnlyTheReadersOwn(t *testing.T) {
	h, s := rowsServer(t)
	acme := embedToken(t, s, "acme", "")

	var got run.MarkRows
	w := postJSON(h, "/v1/embed/reports/drops/rows", acme, map[string]any{"block": 0, "x": "acme"})
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &got) != nil {
		t.Fatalf("rows answered %d: %.200s", w.Code, w.Body)
	}
	if len(got.Rows) != run.MarkRowsMost || !got.More {
		t.Errorf("acme's 200 drops gave %d rows, more=%v — want the first %d and more", len(got.Rows), got.More, run.MarkRowsMost)
	}

	w = postJSON(h, "/v1/embed/reports/drops/rows", acme, map[string]any{"block": 0, "x": "globex"})
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &got) != nil {
		t.Fatalf("rows answered %d: %.200s", w.Code, w.Body)
	}
	if len(got.Rows) != 0 {
		t.Errorf("acme read %d of globex's rows by naming their bar", len(got.Rows))
	}
}

func TestRowsAreRefusedToAnyoneARenderIsRefusedTo(t *testing.T) {
	h, s := rowsServer(t)
	acme := embedToken(t, s, "acme", "")
	if w := postJSON(h, "/v1/embed/reports/drops/rows", "not-a-token", map[string]any{"block": 0, "x": "acme"}); w.Code != http.StatusUnauthorized {
		t.Errorf("no token: %d", w.Code)
	}
	other := embedToken(t, s, "acme", "another-report")
	if w := postJSON(h, "/v1/embed/reports/drops/rows", other, map[string]any{"block": 0, "x": "acme"}); w.Code != http.StatusForbidden {
		t.Errorf("a token for another report: %d", w.Code)
	}
	if w := postJSON(h, "/v1/embed/reports/drops/rows", acme, map[string]any{"block": 3, "x": "acme"}); w.Code != http.StatusBadRequest {
		t.Errorf("no such block: %d", w.Code)
	}
	if w := postJSON(h, "/v1/embed/reports/drops/rows", acme, map[string]any{"block": 0, "sql": "1=1"}); w.Code != http.StatusBadRequest {
		t.Errorf("a field it does not know: %d", w.Code)
	}
}
