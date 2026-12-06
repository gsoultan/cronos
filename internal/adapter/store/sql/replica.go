// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Replica copies one organization's served projects out of the platform's
// store and into a worker's, table by table.

package sql

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"strings"

	"github.com/gsoultan/cronos/internal/app/vault"
	"github.com/gsoultan/cronos/internal/core/worker"
)

/*
What a worker holds of an organization, and the filter that decides it.

Every table here is listed with the clause that limits it to the organization's
served projects and the people in them, and that list is the whole of what
crosses to a worker. Not here, deliberately: platform administrators, setup,
invitations and password resets (those happen on the platform), the workers
themselves, run history (each side keeps its own), and the secrets table, whose
values travel opened and are sealed again by the worker under its own key.

A worker's store holds one organization, so applying a snapshot replaces each
of these tables whole. The one exception is the line drawn under a person's
sessions: one drawn on the worker by "sign out everywhere" must survive a sync
that has not heard of it, so the later of the two lines wins.
*/

// replicated is the order tables are written in, and the only tables a
// snapshot may name.
var replicated = []string{
	"cronos_definitions", "cronos_users", "cronos_memberships", "cronos_org_roles",
	"cronos_factors", "cronos_recovery_codes", "cronos_user_scopes",
	"cronos_groups", "cronos_group_members", "cronos_report_grants", "cronos_policies",
	"cronos_sessions_cut",
}

// people is everybody who may enter one of the served projects: a member of
// one, or holding a role in the organization.
const people = `(SELECT user_id FROM cronos_memberships WHERE org = {org} AND project IN ({projects})
	UNION SELECT user_id FROM cronos_org_roles WHERE org = {org})`

// filters are the WHERE clause for each table, with {org} and {projects} where
// the organization and its served projects are bound.
var filters = map[string]string{
	"cronos_definitions":    "org = {org} AND project IN ({projects})",
	"cronos_memberships":    "org = {org} AND project IN ({projects})",
	"cronos_org_roles":      "org = {org}",
	"cronos_users":          "id IN " + people,
	"cronos_factors":        "user_id IN " + people,
	"cronos_recovery_codes": "user_id IN " + people,
	"cronos_user_scopes":    "user_id IN " + people,
	"cronos_sessions_cut":   "user_id IN " + people,
	"cronos_groups":         "org = {org} AND project IN ({projects})",
	"cronos_group_members": `group_id IN (SELECT id FROM cronos_groups
		WHERE org = {org} AND project IN ({projects}))`,
	"cronos_report_grants": "org = {org} AND project IN ({projects})",
	"cronos_policies":      "org = {org} AND project IN ({projects})",
}

// Export reads one organization's served projects, as rows by table, and the
// sealed secrets of those projects.
func (s *Store) Export(ctx context.Context, org string, projects []string) (map[string][]worker.Row, []vault.Stored, error) {
	if org == "" || len(projects) == 0 {
		return nil, nil, fmt.Errorf("sql: export needs an organization and its projects")
	}
	out := map[string][]worker.Row{}
	for _, table := range replicated {
		where, bound := bind(filters[table], org, projects)
		rows, err := s.readRows(ctx, "SELECT * FROM "+table+" WHERE "+where, bound)
		if err != nil {
			return nil, nil, fmt.Errorf("sql: exporting %s: %w", table, err)
		}
		out[table] = rows
	}
	var secrets []vault.Stored
	for _, p := range projects {
		of, err := s.sealedOf(ctx, org, p)
		if err != nil {
			return nil, nil, err
		}
		secrets = append(secrets, of...)
	}
	return out, secrets, nil
}

// bind replaces {org} and {projects} with placeholders, in order, and returns
// the values that go in them.
func bind(clause, org string, projects []string) (string, []any) {
	var b strings.Builder
	var out []any
	for rest := clause; ; {
		o, p := strings.Index(rest, "{org}"), strings.Index(rest, "{projects}")
		switch {
		case o < 0 && p < 0:
			b.WriteString(rest)
			return b.String(), out
		case p < 0 || (o >= 0 && o < p):
			b.WriteString(rest[:o] + "?")
			out, rest = append(out, org), rest[o+len("{org}"):]
		default:
			b.WriteString(rest[:p] + strings.TrimSuffix(strings.Repeat("?, ", len(projects)), ", "))
			for _, pj := range projects {
				out = append(out, pj)
			}
			rest = rest[p+len("{projects}"):]
		}
	}
}

func (s *Store) readRows(ctx context.Context, query string, args []any) ([]worker.Row, error) {
	rows, err := s.db.QueryContext(ctx, s.sql(query), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	out := []worker.Row{}
	for rows.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, err
		}
		row := worker.Row{}
		for i, c := range cols {
			if b, ok := vals[i].([]byte); ok {
				vals[i] = string(b)
			}
			row[c] = vals[i]
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

func (s *Store) sealedOf(ctx context.Context, org, project string) ([]vault.Stored, error) {
	rows, err := s.db.QueryContext(ctx, s.sql(`
		SELECT name, sealed, updated_at, updated_by FROM cronos_secrets
		WHERE org = ? AND project = ? ORDER BY name`), org, project)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []vault.Stored
	for rows.Next() {
		st := vault.Stored{Org: org, Project: project}
		var at string
		if err := rows.Scan(&st.Name, &st.Sealed, &at, &st.UpdatedBy); err != nil {
			return nil, err
		}
		st.UpdatedAt = unstampNano(at)
		out = append(out, st)
	}
	return out, rows.Err()
}

// column is a name a snapshot may use: what a schema could have, and nothing a
// statement could be smuggled in through.
var column = regexp.MustCompile(`^[a-z_][a-z0-9_]{0,62}$`)

// Replace makes this store's copy of the replicated tables exactly tables,
// in one transaction.
func (s *Store) Replace(ctx context.Context, tables map[string][]worker.Row) error {
	for name := range tables {
		if _, ok := filters[name]; !ok {
			return fmt.Errorf("sql: a snapshot named %q, which is not replicated", name)
		}
	}
	return s.inTx(ctx, func(tx *sql.Tx) error {
		cuts, err := s.localCuts(ctx, tx)
		if err != nil {
			return err
		}
		for _, table := range replicated {
			if _, err := tx.ExecContext(ctx, "DELETE FROM "+table); err != nil {
				return err
			}
			for _, row := range tables[table] {
				if err := s.insertRow(ctx, tx, table, row); err != nil {
					return fmt.Errorf("sql: replacing %s: %w", table, err)
				}
			}
		}
		return s.keepLaterCuts(ctx, tx, cuts)
	})
}

func (s *Store) insertRow(ctx context.Context, tx *sql.Tx, table string, row worker.Row) error {
	cols := make([]string, 0, len(row))
	vals := make([]any, 0, len(row))
	for c, v := range row {
		if !column.MatchString(c) {
			return fmt.Errorf("a column named %q", c)
		}
		cols = append(cols, c)
		vals = append(vals, cell(v))
	}
	marks := strings.TrimSuffix(strings.Repeat("?, ", len(cols)), ", ")
	_, err := tx.ExecContext(ctx, s.sql(
		"INSERT INTO "+table+" ("+strings.Join(cols, ", ")+") VALUES ("+marks+")"), vals...)
	return err
}

// cell turns a decoded JSON value into one a driver takes: a whole number
// arrives as float64 and goes in as an integer.
func cell(v any) any {
	if f, ok := v.(float64); ok && f == float64(int64(f)) {
		return int64(f)
	}
	return v
}

func (s *Store) localCuts(ctx context.Context, tx *sql.Tx) (map[string]string, error) {
	rows, err := tx.QueryContext(ctx, "SELECT user_id, at FROM cronos_sessions_cut")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var id, at string
		if err := rows.Scan(&id, &at); err != nil {
			return nil, err
		}
		out[id] = at
	}
	return out, rows.Err()
}

// keepLaterCuts restores a line drawn here that is later than the platform's.
// Stamps are UTC RFC 3339, so the later one is the greater string.
func (s *Store) keepLaterCuts(ctx context.Context, tx *sql.Tx, cuts map[string]string) error {
	for id, at := range cuts {
		if _, err := tx.ExecContext(ctx, s.sql(`
			INSERT INTO cronos_sessions_cut (user_id, at) VALUES (?, ?)
			ON CONFLICT (user_id) DO UPDATE SET at = EXCLUDED.at
			WHERE cronos_sessions_cut.at < EXCLUDED.at`), id, at); err != nil {
			return err
		}
	}
	return nil
}
