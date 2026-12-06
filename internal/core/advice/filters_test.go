// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests that a statement's filters are read with their operators and functions.

package advice

import (
	"fmt"
	"testing"
)

func TestFiltersReadWhatEachWhereCompares(t *testing.T) {
	cases := map[string]string{
		"select sum(amount) from orders where region = ? and ordered_at >= ? group by region":         "[{region = } {ordered_at >= }]",
		"select * from (select * from \"public\".\"orders\" where \"o\".\"customer_id\" in (?)) as d": "[{customer_id in }]",
		"select x from t where date_trunc(?, ordered_at) between ? and ? order by x":                  "[{ordered_at between date_trunc}]",
		"select x from t where lower(name) like ? and cast(code as text) = ?":                         "[{name like lower} {code = cast}]",
		"select case when a = ? then ? end from t":                                                    "[]",
		"select a from t where b = ? group by a having sum(c) > ?":                                    "[{b = }]",
		"select a from t join u on t.id = u.id where t.status <> ? and u.kind is null":                "[{status <> } {kind is }]",
		"select a from t where convert_implicit(nvarchar(?), dbo.orders.region, ?) = ?":               "[{region = convert_implicit}]",
	}
	for in, want := range cases {
		if got := fmt.Sprint(filters(in)); got != want {
			t.Errorf("filters(%q)\n got %s\nwant %s", in, got, want)
		}
	}
}
