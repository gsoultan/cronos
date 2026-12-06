// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests a moved dataset keeps everything its author wrote but where it reads.

package yaml_test

import (
	"strings"
	"testing"

	codec "github.com/gsoultan/cronos/internal/adapter/codec/yaml"
	"github.com/gsoultan/cronos/internal/core/definition"
)

const before = `apiVersion: cronos.dev/v1
kind: Dataset
metadata:
  name: orders
spec:
  # where the orders are
  sources:
    - ref: warehouse
  query: |
    SELECT id, placed::date AS day FROM orders
    WHERE region = {{ .params.region }}
  rowLevelSecurity:
    - predicate: "tenant_id = {{ .principal.tenant }}"
  fields:
    - {name: id, type: string, role: dimension}
`

func TestMovedChangesOnlyWhereItReadsAndHow(t *testing.T) {
	ds := definition.Dataset{
		Query:            "SELECT id, CAST(placed AS Date32) AS day FROM orders\nWHERE region = {{ .params.region }}\n",
		RowLevelSecurity: []definition.RowScope{{Predicate: "tenant_id = toString({{ .principal.tenant }})"}},
	}
	raw, err := codec.Moved([]byte(before), "warehouse", "lake", ds)
	if err != nil {
		t.Fatal(err)
	}
	got := string(raw)
	for _, want := range []string{"# where the orders are", "- ref: lake", "CAST(placed AS Date32)",
		"query: |", "toString({{ .principal.tenant }})", "{name: id, type: string, role: dimension}"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
	back, err := codec.Loader{}.Dataset(raw)
	if err != nil || back.Sources[0].Ref != "lake" || back.Query != ds.Query {
		t.Fatalf("does not load back: %v\n%s", err, got)
	}
	if _, err := codec.Moved([]byte(before), "elsewhere", "lake", ds); err == nil {
		t.Error("moved a dataset that does not read the source")
	}
}
