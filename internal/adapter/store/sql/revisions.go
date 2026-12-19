// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Revisions lists a definition's versions with when and by whom.

package sql

import (
	"context"
	"time"

	"github.com/gsoultan/cronos/internal/app/publish"
	"github.com/gsoultan/cronos/internal/core/principal"
)

// Revisions lists a definition's versions, last saved first.
//
// By is the person's name or email where the saver is a user here, and the
// subject as recorded otherwise: a deployment pipeline's key has no name.
func (s *Store) Revisions(ctx context.Context, pr principal.Principal,
	kind, name string) ([]publish.Revision, error) {

	if err := tenant(pr); err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, s.sql(`
		SELECT v.version, v.created_at, v.created_by, COALESCE(u.name, ''), COALESCE(u.email, '')
		FROM cronos_definition_versions v
		LEFT JOIN cronos_users u ON u.id = v.created_by
		WHERE v.org = ? AND v.project = ? AND v.kind = ? AND v.name = ?
		ORDER BY v.created_at DESC, v.version`),
		pr.OrgID, pr.ProjectID, kind, name)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []publish.Revision
	for rows.Next() {
		var r publish.Revision
		var at, who, person, email string
		if err := rows.Scan(&r.Version, &at, &who, &person, &email); err != nil {
			return nil, err
		}
		r.At, _ = time.Parse(time.RFC3339, at)
		r.By = firstOf(person, email, who)
		out = append(out, r)
	}
	return out, rows.Err()
}

func firstOf(s ...string) string {
	for _, v := range s {
		if v != "" {
			return v
		}
	}
	return ""
}
