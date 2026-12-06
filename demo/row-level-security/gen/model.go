// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// The sample's company: where it works, how it is organised, who reports to whom.

package main

import "fmt"

// place is a location, with the word a position title uses for it.
type place struct{ id, city, country string }

var places = []place{
	{"JKT", "Jakarta", "Indonesia"},
	{"SBY", "Surabaya", "Indonesia"},
	{"SGP", "Singapore", "Singapore"},
}

// unit is a department inside one organization, and what its people are called.
type unit struct{ org, dept, lead, staff string }

var units = []unit{
	{"RET", "SALES", "Sales lead", "Sales associate"},
	{"RET", "STORE", "Store supervisor", "Store assistant"},
	{"LOG", "WH", "Warehouse lead", "Warehouse operator"},
	{"LOG", "FLEET", "Fleet lead", "Driver"},
}

// staffPerTeam is how many people each lead has. Five keeps every team visible
// on one screen and the whole company at 81 people.
const staffPerTeam = 5

// position is a seat in the org chart. Exactly one employee holds each.
type position struct {
	id, title, parent, loc, org, dept string
	level                             int
}

// positions builds the chart top down: a chief executive, a director per
// organization, a manager per organization in each city, a lead per
// department there, and their staff.
func positions() []position {
	ps := []position{
		{"P-CEO", "Chief executive", "", "JKT", "HQ", "EXEC", 1},
		{"P-RET", "Director, Retail", "P-CEO", "JKT", "RET", "MGMT", 2},
		{"P-LOG", "Director, Logistics", "P-CEO", "SGP", "LOG", "MGMT", 2},
	}
	orgName := map[string]string{"RET": "Retail", "LOG": "Logistics"}
	for _, pl := range places {
		for _, org := range []string{"RET", "LOG"} {
			mgr := fmt.Sprintf("P-%s-%s", org, pl.id)
			ps = append(ps, position{mgr, orgName[org] + " manager, " + pl.city,
				"P-" + org, pl.id, org, "MGMT", 3})
			for _, u := range units {
				if u.org != org {
					continue
				}
				lead := fmt.Sprintf("%s-%s", mgr, u.dept)
				ps = append(ps, position{lead, u.lead + ", " + pl.city, mgr, pl.id, org, u.dept, 4})
				for n := 1; n <= staffPerTeam; n++ {
					ps = append(ps, position{fmt.Sprintf("%s-%d", lead, n),
						u.staff + ", " + pl.city, lead, pl.id, org, u.dept, 5})
				}
			}
		}
	}
	return ps
}

// closure is every (ancestor, descendant, depth) pair, each position
// included as its own ancestor at depth 0 — so "my position and everyone
// under it" is one join, with no special case for "my position".
func closure(ps []position) [][]any {
	parent := map[string]string{}
	for _, p := range ps {
		parent[p.id] = p.parent
	}
	var rows [][]any
	for _, p := range ps {
		depth := 0
		for at := p.id; at != ""; at = parent[at] {
			rows = append(rows, []any{at, p.id, depth})
			depth++
		}
	}
	return rows
}
