// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Grants reads every grant in a project, in one query.

package sql

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/gsoultan/cronos/internal/core/access"
	"github.com/gsoultan/cronos/internal/core/principal"
)

/*
Groups, report grants, and the row scope a person reads through.

Three reads on the sign-in path and one on every catalogue, so the shapes here
are chosen to be one query each rather than one per row. A permission check that
costs a round trip per report is a permission check somebody caches badly.

Everything is scoped by org and project in the statement itself, never by the
caller remembering to. A grant is a permission, and a permission query that can
be written without its tenancy is one that eventually is.
*/

// ErrScopeConflict means two groups confine the same field differently, so
// there is no single answer to what their shared member may read.
var ErrScopeConflict = errors.New("store: two groups disagree about the same scope field")

/*
Confinement is what a person reads through, resolved once at sign-in.

Their own scope wins outright where they have one. Otherwise their groups' are
merged, and two groups setting the same field to different values is refused
rather than resolved: picking one silently is how somebody ends up reading a
region nobody granted them, and picking the union is how a confinement widens
by adding a group that was supposed to narrow.
*/
func (s *Store) Confinement(ctx context.Context, org, project, userID string) (map[string]string, error) {
	own, err := s.userScope(ctx, org, project, userID)
	if err != nil {
		return nil, err
	}
	if len(own) > 0 {
		return own, nil
	}

	/*
	   The caller's own project, and this join is why the argument exists.

	   cronos_group_members carries no tenancy of its own — it is a group id and
	   a user id — so without the predicate below a membership row created in
	   another project answers here. A person's account is bound to one tenant
	   and cannot act in two, but a row can outlive a move and an administrator
	   in another project can create one, so the query has to say which project
	   it is asking about rather than trusting the rows it finds.
	*/
	rows, err := s.db.QueryContext(ctx, s.sql(`
		SELECT g.name, g.scope FROM cronos_groups g
		JOIN cronos_group_members m ON m.group_id = g.id
		WHERE m.user_id = ? AND g.org = ? AND g.project = ?`), userID, org, project)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	merged := map[string]string{}
	from := map[string]string{} // field -> the group that set it, for the message
	for rows.Next() {
		var name, raw string
		if err := rows.Scan(&name, &raw); err != nil {
			return nil, err
		}
		scope, err := confinementFrom(raw)
		if err != nil {
			return nil, fmt.Errorf("group %q: %w", name, err)
		}
		for field, value := range scope {
			if was, seen := merged[field]; seen && was != value {
				return nil, fmt.Errorf("%w: %q says %s=%q and %q says %s=%q",
					ErrScopeConflict, from[field], field, was, name, field, value)
			}
			merged[field], from[field] = value, name
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(merged) == 0 {
		// Nil rather than an empty map, because principal.RowScoped counts
		// entries and an empty map must not read as a confinement.
		return nil, nil
	}
	return merged, nil
}

func (s *Store) userScope(ctx context.Context, org, project, userID string) (map[string]string, error) {
	var raw string
	// Joined to the account so the row and the project agree. A token's org and
	// project come from the account's own row, so these always match today —
	// the join is here so that stays true of a deployment where they might not.
	err := s.db.QueryRowContext(ctx, s.sql(`
		SELECT s.scope FROM cronos_user_scopes s
		JOIN cronos_users u ON u.id = s.user_id
		WHERE s.user_id = ? AND u.org = ? AND u.project = ?`), userID, org, project).Scan(&raw)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return confinementFrom(raw)
}

/*
GroupsOf names the groups somebody belongs to in one project, for the access
decision.

Scoped by project, and that is load-bearing rather than tidy. A grant to a group
names it by *name*, and names are unique per project only — so a membership row
pointing at a same-named group in another project would satisfy a grant here.
See Confinement for how such a row comes to exist.
*/
func (s *Store) GroupsOf(ctx context.Context, org, project, userID string) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, s.sql(`
		SELECT g.name FROM cronos_groups g
		JOIN cronos_group_members m ON m.group_id = g.id
		WHERE m.user_id = ? AND g.org = ? AND g.project = ?
		ORDER BY g.name`), userID, org, project)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		out = append(out, name)
	}
	return out, rows.Err()
}

/*
Grants reads every grant in a project, in one query.

The whole project rather than one report because the catalogue needs all of
them at once, and asking per report is a query per row of a list. Callers
narrow with access.For, which is the only place that filtering is written.
*/
func (s *Store) Grants(ctx context.Context, org, project string) ([]access.Grant, error) {
	rows, err := s.db.QueryContext(ctx, s.sql(`
		SELECT report, kind, subject FROM cronos_report_grants
		WHERE org = ? AND project = ?`), org, project)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []access.Grant
	for rows.Next() {
		var g access.Grant
		if err := rows.Scan(&g.Report, &g.Kind, &g.Subject); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

/*
Grant records that somebody may open a report. Idempotent: granting twice is
what a second administrator does, and it is not an error.

The subject has to exist here, which is the same check AddToGroup makes and for
a sharper reason. A grant to an id nobody holds matches nobody, and the first
grant on a report is what makes it restricted — so one mistyped account id does
not grant nothing, it closes the report to everybody who could read it a moment
ago and opens it to no one. Nothing in the answer says so: the grant is listed,
the padlock appears, and the report is simply gone from everybody's catalogue.

Revoking is deliberately not checked the same way. An account removed from the
project leaves its grants behind, and a grant nobody can revoke because its
subject no longer exists is a row only a database prompt can remove.
*/
func (s *Store) Grant(ctx context.Context, pr principal.Principal, g access.Grant) error {
	if g.Report == "" || g.Subject == "" {
		// A blank subject matches nobody in access.Allowed, so a row holding
		// one is a permission that looks granted and is not.
		return fmt.Errorf("a grant names a report and a subject")
	}
	switch g.Kind {
	case access.KindUser:
		if !s.inProject(ctx, pr, g.Subject) {
			return fmt.Errorf("%w: no account %q in %s/%s",
				access.ErrNoSuchSubject, g.Subject, pr.OrgID, pr.ProjectID)
		}
	case access.KindGroup:
		// By name, because that is what a grant stores and what GroupsOf
		// returns. An id would be a third spelling of the same thing.
		if !s.groupNamed(ctx, pr, g.Subject) {
			return fmt.Errorf("%w: no group named %q in %s/%s",
				access.ErrNoSuchSubject, g.Subject, pr.OrgID, pr.ProjectID)
		}
	case access.KindInvited:
		// An invitation that is still outstanding. An accepted one is an
		// account and should be granted as one; an expired one is a promise
		// to somebody who can no longer arrive.
		if !s.invited(ctx, pr, g.Subject) {
			return fmt.Errorf("%w: nobody is invited at %q in %s/%s",
				access.ErrNoSuchSubject, g.Subject, pr.OrgID, pr.ProjectID)
		}
	default:
		return fmt.Errorf("a grant is to a %q or a %q, not %q", access.KindUser, access.KindGroup, g.Kind)
	}

	_, err := s.db.ExecContext(ctx, s.sql(`
		INSERT INTO cronos_report_grants (org, project, report, kind, subject, granted_at, granted_by)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (org, project, report, kind, subject) DO NOTHING`),
		pr.OrgID, pr.ProjectID, g.Report, string(g.Kind), g.Subject,
		time.Now().UTC().Format(time.RFC3339), pr.Subject)
	return err
}

// RevokeGrant takes one back. Scoped to the caller's project in the statement, so a
// grant in another tenant cannot be removed by naming it.
func (s *Store) RevokeGrant(ctx context.Context, pr principal.Principal, g access.Grant) error {
	_, err := s.db.ExecContext(ctx, s.sql(`
		DELETE FROM cronos_report_grants
		WHERE org = ? AND project = ? AND report = ? AND kind = ? AND subject = ?`),
		pr.OrgID, pr.ProjectID, g.Report, string(g.Kind), g.Subject)
	return err
}

/*
confinementFrom reads a stored scope, treating empty as none.

Distinct from decodeScope in shares.go, which returns nil for malformed JSON,
and the difference is the direction each fails in. A share with no scope matches
no rows, so swallowing the error there fails closed. A person with no
confinement reads everything, so swallowing it here would quietly lift a
confinement somebody set — which is why this one returns the error and its
callers refuse the sign-in rather than widening it.
*/
func confinementFrom(raw string) (map[string]string, error) {
	if raw == "" || raw == "{}" {
		return nil, nil
	}
	var out map[string]string
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return nil, fmt.Errorf("scope is not a JSON object of strings: %w", err)
	}
	if len(out) == 0 {
		return nil, nil
	}
	return out, nil
}

/* -- managing groups ------------------------------------------------------- */

// Groups lists a project's groups with their membership counts.
func (s *Store) Groups(ctx context.Context, org, project string) ([]access.Group, error) {
	rows, err := s.db.QueryContext(ctx, s.sql(`
		SELECT g.id, g.name, g.scope,
		       (SELECT COUNT(*) FROM cronos_group_members m WHERE m.group_id = g.id)
		FROM cronos_groups g
		WHERE g.org = ? AND g.project = ?
		ORDER BY g.name`), org, project)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []access.Group
	for rows.Next() {
		var g access.Group
		var raw string
		if err := rows.Scan(&g.ID, &g.Name, &raw, &g.Members); err != nil {
			return nil, err
		}
		if g.Scope, err = confinementFrom(raw); err != nil {
			return nil, fmt.Errorf("group %q: %w", g.Name, err)
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

// CreateGroup adds one, with the scope its members will read through.
func (s *Store) CreateGroup(ctx context.Context, pr principal.Principal, name string,
	scope map[string]string) (access.Group, error) {

	if name == "" {
		return access.Group{}, fmt.Errorf("a group has a name")
	}
	raw, err := json.Marshal(scopeOrEmpty(scope))
	if err != nil {
		return access.Group{}, err
	}

	g := access.Group{ID: groupID(), Name: name, Scope: scope}
	_, err = s.db.ExecContext(ctx, s.sql(`
		INSERT INTO cronos_groups (id, org, project, name, scope, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`),
		g.ID, pr.OrgID, pr.ProjectID, name, string(raw),
		time.Now().UTC().Format(time.RFC3339))
	return g, err
}

// SetGroupScope changes what a group's members read through.
//
// Scoped to the caller's project in the statement: a group id from another
// tenant names nothing here, so it cannot be re-pointed by guessing one.
func (s *Store) SetGroupScope(ctx context.Context, pr principal.Principal,
	id string, scope map[string]string) error {

	raw, err := json.Marshal(scopeOrEmpty(scope))
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, s.sql(`
		UPDATE cronos_groups SET scope = ?
		WHERE id = ? AND org = ? AND project = ?`),
		string(raw), id, pr.OrgID, pr.ProjectID)
	return err
}

/*
DeleteGroup removes a group, its membership and every grant naming it.

All three, because a grant to a group nobody can join is a permission that
looks live in a list and opens nothing — and worse, a group recreated under the
same name would silently inherit it.
*/
func (s *Store) DeleteGroup(ctx context.Context, pr principal.Principal, id string) error {
	var name string
	err := s.db.QueryRowContext(ctx, s.sql(`
		SELECT name FROM cronos_groups WHERE id = ? AND org = ? AND project = ?`),
		id, pr.OrgID, pr.ProjectID).Scan(&name)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}

	for _, statement := range []struct {
		sql  string
		args []any
	}{
		{`DELETE FROM cronos_group_members WHERE group_id = ?`, []any{id}},
		{`DELETE FROM cronos_report_grants
		  WHERE org = ? AND project = ? AND kind = 'group' AND subject = ?`,
			[]any{pr.OrgID, pr.ProjectID, name}},
		{`DELETE FROM cronos_groups WHERE id = ? AND org = ? AND project = ?`,
			[]any{id, pr.OrgID, pr.ProjectID}},
	} {
		if _, err := s.db.ExecContext(ctx, s.sql(statement.sql), statement.args...); err != nil {
			return err
		}
	}
	return nil
}

// AddToGroup puts somebody in one. Idempotent, like Grant.
func (s *Store) AddToGroup(ctx context.Context, pr principal.Principal, id, userID string) error {
	if !s.ownsGroup(ctx, pr, id) {
		return fmt.Errorf("no such group")
	}
	/*
	   And the person, which this did not check.

	   ownsGroup proves the group is the caller's. Nothing proved the same of
	   the account, and the id comes straight from a request body — so an
	   administrator could bind any account in the deployment to a group whose
	   name they choose. Paired with a grant to that name in the account's own
	   project, that is somebody granting themselves a report they were refused.
	*/
	if !s.inProject(ctx, pr, userID) {
		return fmt.Errorf("no such person in this project")
	}
	_, err := s.db.ExecContext(ctx, s.sql(`
		INSERT INTO cronos_group_members (group_id, user_id, added_at) VALUES (?, ?, ?)
		ON CONFLICT (group_id, user_id) DO NOTHING`),
		id, userID, time.Now().UTC().Format(time.RFC3339))
	return err
}

// RemoveFromGroup takes somebody out.
func (s *Store) RemoveFromGroup(ctx context.Context, pr principal.Principal, id, userID string) error {
	if !s.ownsGroup(ctx, pr, id) {
		return fmt.Errorf("no such group")
	}
	_, err := s.db.ExecContext(ctx, s.sql(`
		DELETE FROM cronos_group_members WHERE group_id = ? AND user_id = ?`), id, userID)
	return err
}

// MembersOf names the accounts in a group.
func (s *Store) MembersOf(ctx context.Context, pr principal.Principal, id string) ([]string, error) {
	if !s.ownsGroup(ctx, pr, id) {
		return nil, fmt.Errorf("no such group")
	}
	rows, err := s.db.QueryContext(ctx, s.sql(`
		SELECT user_id FROM cronos_group_members WHERE group_id = ? ORDER BY user_id`), id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// SetUserScope confines one person directly, overriding their groups'.
func (s *Store) SetUserScope(ctx context.Context, pr principal.Principal,
	userID string, scope map[string]string) error {

	/*
	   The person, before their confinement is touched at all.

	   cronos_user_scopes is keyed by account and carries no tenancy of its own,
	   and the principal was read only for set_by — so this changed, and more to
	   the point *deleted*, the personal scope of any account in the deployment.
	   Deleting one widens what somebody sees: a person's own scope overrides
	   their groups', so removing it drops them back to whatever their groups
	   say, or to nothing at all.

	   Not reachable today — nothing routes here — and fixed anyway, because the
	   gap is in the method rather than in the route, and the route is the part
	   somebody adds later without re-reading this.
	*/
	if !s.inProject(ctx, pr, userID) {
		return fmt.Errorf("no such person in this project")
	}

	if len(scope) == 0 {
		_, err := s.db.ExecContext(ctx, s.sql(`
			DELETE FROM cronos_user_scopes WHERE user_id = ?`), userID)
		return err
	}
	raw, err := json.Marshal(scope)
	if err != nil {
		return err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	_, err = s.db.ExecContext(ctx, s.sql(`
		INSERT INTO cronos_user_scopes (user_id, scope, set_at, set_by) VALUES (?, ?, ?, ?)
		ON CONFLICT (user_id) DO UPDATE SET scope = ?, set_at = ?, set_by = ?`),
		userID, string(raw), now, pr.Subject, string(raw), now, pr.Subject)
	return err
}

// inProject reports whether an account belongs to the caller's project.
//
// Membership rows carry no tenancy, so this is where it is established: a row
// may only ever join two things that are already in the same project.
func (s *Store) inProject(ctx context.Context, pr principal.Principal, userID string) bool {
	var one int
	err := s.db.QueryRowContext(ctx, s.sql(`
		SELECT 1 FROM cronos_users WHERE id = ? AND org = ? AND project = ?`),
		userID, pr.OrgID, pr.ProjectID).Scan(&one)
	return err == nil
}

/*
invited reports whether an invitation to that address is still outstanding
here.

Outstanding, not merely present: an accepted invitation is an account, and
granting to the address rather than the account would write a row that never
becomes anything — the rewrite happens on acceptance and that has already
happened. An expired one is somebody who cannot arrive.
*/
func (s *Store) invited(ctx context.Context, pr principal.Principal, email string) bool {
	var one int
	err := s.db.QueryRowContext(ctx, s.sql(`
		SELECT 1 FROM cronos_invitations
		WHERE email = ? AND org = ? AND project = ?
		  AND accepted_at IS NULL AND expires_at > ?`),
		email, pr.OrgID, pr.ProjectID, stamp(s.now())).Scan(&one)
	return err == nil
}

// groupNamed reports whether the caller's project has a group of that name.
//
// By name rather than by id because a grant names a group the way a person
// reads it, and names are unique per project — which is also why the tenancy
// is in the statement: "finance" exists in more organisations than one.
func (s *Store) groupNamed(ctx context.Context, pr principal.Principal, name string) bool {
	var one int
	err := s.db.QueryRowContext(ctx, s.sql(`
		SELECT 1 FROM cronos_groups WHERE name = ? AND org = ? AND project = ?`),
		name, pr.OrgID, pr.ProjectID).Scan(&one)
	return err == nil
}

// ownsGroup reports whether the group is the caller's project's, so every
// membership write is refused for a group in another tenant.
func (s *Store) ownsGroup(ctx context.Context, pr principal.Principal, id string) bool {
	var one int
	err := s.db.QueryRowContext(ctx, s.sql(`
		SELECT 1 FROM cronos_groups WHERE id = ? AND org = ? AND project = ?`),
		id, pr.OrgID, pr.ProjectID).Scan(&one)
	return err == nil
}

// scopeOrEmpty keeps a nil scope out of the column as "null".
func scopeOrEmpty(s map[string]string) map[string]string {
	if s == nil {
		return map[string]string{}
	}
	return s
}

// groupID names a group.
//
// Random rather than derived from the name: a group can be renamed, and an id
// that spells its old name is a grant nobody can read the meaning of.
func groupID() string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		// crypto/rand does not fail in practice, and a group that could not be
		// named must not be one that silently shares an id with another.
		return "grp_" + strconv.FormatInt(time.Now().UnixNano(), 36)
	}
	return "grp_" + hex.EncodeToString(b[:])
}
