// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// The sample's tables, in the order they are created, with the access rules.

package main

// rules are the sample's access rules: who reads which rows. Each viewer is
// confined to the scope `viewer: <key>`, and these rows say what that key may
// read. Fajar has none, which is the point of Fajar.
var rules = [][]any{
	{"R-01", "ana", "unit", "JKT", "RET", "SALES", "", "Jakarta, Retail, Sales: one location, one organization, one department"},
	{"R-02", "budi", "unit", "*", "RET", "*", "", "All of Retail, in every location"},
	{"R-03", "citra", "unit", "SBY", "*", "*", "", "Everything in Surabaya, whichever organization"},
	{"R-04", "dewi", "team", "", "", "", "P-RET-JKT", "Her own position and everyone who reports into it"},
	{"R-05", "eko", "unit", "*", "*", "FLEET", "", "Fleet, everywhere"},
	{"R-06", "eko", "team", "", "", "", "P-LOG-SGP-WH", "And his own warehouse team"},
	{"R-07", "gita", "team", "", "", "", "P-CEO", "The top of the chart, so everyone"},
}

func model() []table {
	ps := positions()
	pos := make([][]any, len(ps))
	for i, p := range ps {
		pos[i] = []any{p.id, p.title, p.parent, p.loc, p.org, p.dept, p.level}
	}
	staff := employees(ps)
	return []table{
		{name: "rls_locations", comment: "Where the company works.",
			cols: cols("id", "name", "country"), key: []string{"id"},
			rows: placeRows()},
		{name: "rls_organizations", comment: "Its organizations: the head office and two businesses.",
			cols: cols("id", "name"), key: []string{"id"},
			rows: [][]any{{"HQ", "Head office"}, {"RET", "Retail"}, {"LOG", "Logistics"}}},
		{name: "rls_departments", comment: "Departments, by function. A department exists in more than one\norganization and location, which is why a rule can name all three.",
			cols: cols("id", "name"), key: []string{"id"},
			rows: [][]any{{"EXEC", "Executive office"}, {"MGMT", "Management"}, {"SALES", "Sales"},
				{"STORE", "Store operations"}, {"WH", "Warehouse"}, {"FLEET", "Fleet"}}},
		{name: "rls_positions", comment: "The org chart. parent_id is the position this one reports to; the chief\nexecutive's is empty.",
			cols: append(cols("id", "title", "parent_id", "location_id", "org_id", "department_id"),
				column{"level", integer}),
			key: []string{"id"}, rows: pos},
		{name: "rls_position_tree", comment: "Every position paired with each position above it, and with itself at\ndepth 0: \"everyone under P\" is `WHERE ancestor_id = P`, in any database.",
			cols: append(cols("ancestor_id", "descendant_id"), column{"depth", integer}),
			key:  []string{"ancestor_id", "descendant_id"}, rows: closure(ps)},
		{name: "rls_employees", comment: "Who holds each position.",
			cols: append(cols("id", "name", "position_id", "location_id", "org_id", "department_id"),
				column{"hired_on", date}, column{"salary", money}),
			key: []string{"id"}, rows: staff},
		{name: "rls_expense_claims", comment: "What the reports show: expense claims, January to October 2026.",
			cols: []column{{"id", text}, {"employee_id", text}, {"submitted_on", date},
				{"category", text}, {"amount", money}, {"status", text}},
			key: []string{"id"}, rows: claims(staff)},
		{name: "rls_access_rules", comment: "Who may read which rows. A `unit` rule names a location, an organization\nand a department, where * means any. A `team` rule names a position: the\nviewer reads it and everyone under it. A viewer's rules add up; a viewer\nwith none reads nothing.",
			cols: cols("id", "viewer", "rule_type", "location_id", "org_id", "department_id", "position_id", "note"),
			key:  []string{"id"}, rows: rules},
	}
}

func cols(names ...string) []column {
	out := make([]column, len(names))
	for i, n := range names {
		out[i] = column{n, text}
	}
	return out
}

func placeRows() [][]any {
	rows := make([][]any, len(places))
	for i, p := range places {
		rows[i] = []any{p.id, p.city, p.country}
	}
	return rows
}
