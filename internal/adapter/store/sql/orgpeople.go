// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// OrgPeople lists everybody who can reach anything in one organization.

package sql

import (
	"context"
	"database/sql"
	"slices"
	"sort"

	"github.com/gsoultan/cronos/internal/core/identity"
)

/*
OrgPeople is everybody in an organization, across its projects.

Three tables answer it between them: accounts that live here, memberships that
reach in from anywhere, and the organization's roles. Read as three queries and
joined here rather than as one statement, because the shape that comes out —
one person, several projects — is not a row, and the counts involved are an
organization's people, not a table scan.

An account from another organization contributes its address, its name and the
grants it holds here. Its home project is not read: it is not this
organization's to show.
*/
func (s *Store) OrgPeople(ctx context.Context, org string) ([]identity.OrgMember, error) {
	byID := map[string]*identity.OrgMember{}
	// Where each account that lives here was created. Its membership row says
	// the same thing and is what entering a project reads, so it wins; this
	// fills in for an account from before memberships were mirrored.
	homes := map[string]identity.ProjectGrant{}
	var order []string

	rows, err := s.db.QueryContext(ctx, s.sql(`
		SELECT u.id, u.email, u.name, u.org, u.project, u.role, u.last_seen, u.disabled
		FROM cronos_users u
		WHERE u.org = ? OR EXISTS (
		  SELECT 1 FROM cronos_memberships m WHERE m.user_id = u.id AND m.org = ?)
		   OR EXISTS (
		  SELECT 1 FROM cronos_org_roles r WHERE r.user_id = u.id AND r.org = ?)`),
		org, org, org)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var (
			m                   identity.OrgMember
			home, project, role string
			seen                sql.NullString
		)
		if err := rows.Scan(&m.ID, &m.Email, &m.Name, &home, &project, &role,
			&seen, &m.Disabled); err != nil {
			_ = rows.Close()
			return nil, err
		}
		m.LastSeen = optional(seen)
		m.Projects = []identity.ProjectGrant{}
		m.Guest = home != org
		if !m.Guest {
			homes[m.ID] = identity.ProjectGrant{Project: project, Role: role}
		}
		byID[m.ID] = &m
		order = append(order, m.ID)
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}

	held, err := s.db.QueryContext(ctx, s.sql(`
		SELECT user_id, project, role FROM cronos_memberships WHERE org = ?
		ORDER BY project`), org)
	if err != nil {
		return nil, err
	}
	for held.Next() {
		var id string
		var g identity.ProjectGrant
		if err := held.Scan(&id, &g.Project, &g.Role); err != nil {
			_ = held.Close()
			return nil, err
		}
		if m := byID[id]; m != nil {
			m.Projects = append(m.Projects, g)
		}
	}
	if err := held.Close(); err != nil {
		return nil, err
	}
	for id, home := range homes {
		m := byID[id]
		at := slices.IndexFunc(m.Projects, func(g identity.ProjectGrant) bool {
			return g.Project == home.Project
		})
		if at < 0 {
			m.Projects = append(m.Projects, home)
			at = len(m.Projects) - 1
		}
		// Home first: it is where their sessions start.
		first := m.Projects[at]
		m.Projects = append([]identity.ProjectGrant{first},
			slices.Delete(slices.Clone(m.Projects), at, at+1)...)
	}

	roles, err := s.OrgRolesIn(ctx, org)
	if err != nil {
		return nil, err
	}
	for id, role := range roles {
		if m := byID[id]; m != nil {
			m.OrgRole = role
		}
	}

	out := make([]identity.OrgMember, 0, len(order))
	for _, id := range order {
		out = append(out, *byID[id])
	}
	// Administrators first, then by address: the question somebody opens
	// this list with is usually "who runs this", then "is so-and-so here".
	sort.SliceStable(out, func(i, j int) bool {
		ri, rj := rank(out[i].OrgRole), rank(out[j].OrgRole)
		if ri != rj {
			return ri < rj
		}
		return out[i].Email < out[j].Email
	})
	return out, nil
}

// OrgRolesIn is who holds an organization role, and which.
func (s *Store) OrgRolesIn(ctx context.Context, org string) (map[string]string, error) {
	rows, err := s.db.QueryContext(ctx, s.sql(
		`SELECT user_id, role FROM cronos_org_roles WHERE org = ?`), org)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := map[string]string{}
	for rows.Next() {
		var id, role string
		if err := rows.Scan(&id, &role); err != nil {
			return nil, err
		}
		out[id] = role
	}
	return out, rows.Err()
}

func rank(orgRole string) int {
	switch orgRole {
	case "owner":
		return 0
	case "admin":
		return 1
	}
	return 2
}
