// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// RewriteVersions passes every stored version of a definition through a
// function, in place.

package sql

import (
	"bytes"
	"context"

	"github.com/gsoultan/cronos/internal/core/principal"
)

/*
RewriteVersions passes every stored version of a definition through fn and
writes back the ones it changed, keeping their version ids. It returns how many
it changed.

For taking a credential out of history (see publish.SealStored), and nothing
else: a version is otherwise the exact bytes a run was reproducible against.
Each write is conditional on the body still being the one read, so two replicas
doing this at once write each version once.
*/
func (s *Store) RewriteVersions(ctx context.Context, pr principal.Principal, kind, name string,
	fn func(raw []byte) ([]byte, error)) (int, error) {

	if err := tenant(pr); err != nil {
		return 0, err
	}
	versions, bodies, err := s.versionBodies(ctx, pr, kind, name)
	if err != nil {
		return 0, err
	}
	changed := 0
	for i, was := range bodies {
		now, err := fn(was)
		if err != nil {
			return changed, err
		}
		if bytes.Equal(now, was) {
			continue
		}
		res, err := s.db.ExecContext(ctx, s.sql(`
			UPDATE cronos_definition_versions SET body = ?
			WHERE org = ? AND project = ? AND kind = ? AND name = ? AND version = ? AND body = ?`),
			now, pr.OrgID, pr.ProjectID, kind, name, versions[i], was)
		if err != nil {
			return changed, err
		}
		if n, err := res.RowsAffected(); err == nil && n > 0 {
			changed++
		}
	}
	return changed, nil
}

func (s *Store) versionBodies(ctx context.Context, pr principal.Principal,
	kind, name string) ([]string, [][]byte, error) {

	rows, err := s.db.QueryContext(ctx, s.sql(`
		SELECT version, body FROM cronos_definition_versions
		WHERE org = ? AND project = ? AND kind = ? AND name = ?`),
		pr.OrgID, pr.ProjectID, kind, name)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	var versions []string
	var bodies [][]byte
	for rows.Next() {
		var v string
		var b []byte
		if err := rows.Scan(&v, &b); err != nil {
			return nil, nil, err
		}
		versions = append(versions, v)
		bodies = append(bodies, b)
	}
	return versions, bodies, rows.Err()
}
