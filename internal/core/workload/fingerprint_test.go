// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests that normalizing a statement keeps its shape and drops every value.

package workload_test

import (
	"strings"
	"testing"

	"github.com/gsoultan/cronos/internal/core/workload"
)

func TestNormalizeKeepsTheShapeAndDropsTheValues(t *testing.T) {
	cases := []struct{ in, want string }{
		{"SELECT region, SUM(amount) FROM orders WHERE region = 'EMEA' AND year = 2026 GROUP BY region",
			"select region, sum(amount) from orders where region = ? and year = ? group by region"},
		{"select *\n  from t where a = $1 and b = $12", "select * from t where a = ? and b = ?"},
		{"SELECT x FROM t WHERE id IN ($1, $2, $3)", "select x from t where id in (?)"},
		{"SELECT x FROM t WHERE id IN (@p1,@p2)", "select x from t where id in (?)"},
		{"SELECT 'it''s -- not a comment' AS s FROM t -- trailing", "select ? as s from t"},
		{"SELECT /* hint */ \"Region\" FROM t2 WHERE v > 1.5e3", "select \"Region\" from t2 where v > ?"},
		{"SELECT a::text FROM t WHERE b = :name", "select a :: text from t where b = ?"},
		{"SELECT n FROM t WHERE r = N'EMEA' AND e = E'\\n' AND x = X'FF'", "select n from t where r = ? and e = ? and x = ?"},
	}
	for _, c := range cases {
		if got := workload.Normalize(c.in); got != c.want {
			t.Errorf("Normalize(%q)\n got %q\nwant %q", c.in, got, c.want)
		}
	}
}

func TestTwoValuesOfOneQueryAreOneStatement(t *testing.T) {
	a := workload.Normalize("SELECT * FROM orders WHERE customer = 'Acme' AND id = 41")
	b := workload.Normalize("select *   from orders where customer='Globex' and id=99")
	if a != b || workload.Fingerprint(a) != workload.Fingerprint(b) {
		t.Fatalf("one statement normalized twice: %q and %q", a, b)
	}
	for _, secret := range []string{"Acme", "Globex", "41", "99"} {
		if strings.Contains(a, secret) {
			t.Fatalf("a value survived normalization: %q in %q", secret, a)
		}
	}
}

func TestConditionColumnsReadsWhatAFilterNarrowsOn(t *testing.T) {
	cases := map[string][]string{
		"(region = ?) and (ordered_at >= ?)":                                    {"region", "ordered_at"},
		"((region) :: text = ? :: text)":                                        {"region"},
		"(\"o\".\"customer_id\" in (?)) and o.status <> ?":                      {"customer_id", "status"},
		"[shop].[dbo].[orders].[region]=[@1]":                                   nil,
		"date_trunc(?, ordered_at) between ? and ?":                             {"ordered_at"},
		"convert_implicit(nvarchar(4000), shop.dbo.orders.region, 0) = N'EMEA'": {"region"},
	}
	for in, want := range cases {
		got := workload.ConditionColumns(workload.Normalize(in))
		if strings.Join(got, ",") != strings.Join(want, ",") {
			t.Errorf("ConditionColumns(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestScrubTakesTheValuesOutOfAnError(t *testing.T) {
	got := workload.Scrub(`pq: invalid input syntax for type integer: "ACME-42" near 'x' at 1.5`)
	if got != "pq: invalid input syntax for type integer: ? near ? at ?" {
		t.Fatalf("%q", got)
	}
}
