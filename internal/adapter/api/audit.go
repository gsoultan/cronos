// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// audit records one action.

package api

import (
	"context"
	"log/slog"
	"time"

	"github.com/gsoultan/cronos/internal/core/principal"
	"github.com/gsoultan/cronos/internal/extension"
)

// The actions this server records. Named constants rather than literals at the
// call sites, because an audit is queried by action and a typo makes one
// action into two that nobody notices until the query returns half of it.
const (
	ActionRead = "report.read"
	// A draft drawn in the builder: rows read from a report nobody has
	// published yet. Apart from report.read so a query for either is exact.
	ActionPreview   = "report.preview"
	ActionPublish   = "definition.publish"
	ActionDelete    = "definition.delete"
	ActionShare     = "share.create"
	ActionShareOpen = "share.open"
	ActionRevoke    = "share.revoke"
	// Who may see what. Recorded because a grant is a permission somebody gave
	// and a scope is a room full of people reading different rows from their
	// next request — an audit that cannot say who changed either answers half
	// the question an auditor asks.
	ActionGrant       = "access.grant"
	ActionRevokeGrant = "access.revoke"
	ActionGroupCreate = "access.group.create"
	ActionGroupDelete = "access.group.delete"
	ActionGroupScope  = "access.group.scope"
	ActionGroupJoin   = "access.group.join"
	ActionGroupLeave  = "access.group.leave"
	ActionUserScope   = "access.person.scope"

	ActionSignIn        = "auth.signin"
	ActionSignOut       = "auth.signout"
	ActionSessionsEnd   = "auth.sessions.end"
	ActionProfileRename = "auth.profile.rename"

	// Platform administration. Their own prefix, because these are the entries
	// somebody reads when asking "who reached across tenants, and when" — and
	// mixed in with ordinary project administration they are impossible to
	// find.
	ActionPlatformAdd     = "platform.person.add"
	ActionPlatformMove    = "platform.person.move"
	ActionPlatformDisable = "platform.person.disable"
	ActionPlatformEnable  = "platform.person.enable"
	ActionPlatformGrant   = "platform.admin.grant"
	ActionOrgRoleGrant    = "org.role.grant"
	ActionOrgRoleRevoke   = "org.role.revoke"
	ActionEnterProject    = "org.project.enter"
	ActionPlatformRevoke  = "platform.admin.revoke"
	ActionUpdateCheck     = "platform.update.check"
	ActionUpdatePolicy    = "platform.update.policy"
	ActionUpdateApply     = "platform.update.apply"
	ActionSetup           = "platform.setup"
	ActionPolicySet       = "project.policy.set"
	ActionSecretSet       = "project.secret.set"
	ActionSecretDelete    = "project.secret.delete"
	ActionFactorAdd       = "auth.factor.add"
	ActionFactorCodes     = "auth.factor.codes"
	// Removing a second factor is the one worth a warning in the log: it is
	// what a social-engineering call asks for, and it is invisible afterwards.
	ActionFactorRemove = "auth.factor.remove"
	// Who has access, and every change to it. The one part of an audit that
	// answers "how did they still have a login in March".
	ActionPersonAdd     = "person.add"
	ActionInvite        = "person.invite"
	ActionInviteAccept  = "person.invite.accept"
	ActionUninvite      = "person.invite.revoke"
	ActionPersonRole    = "person.role"
	ActionPersonDisable = "person.disable"
	ActionPersonEnable  = "person.enable"
	ActionPassword      = "auth.password"
	// A reset asked for and a reset spent, recorded separately. Somebody who
	// asks and never clicks is the ordinary shape of a phishing attempt against
	// the account, and it is invisible if only the successful half is written.
	ActionResetAsk   = "auth.password.reset.ask"
	ActionResetSpend = "auth.password.reset"
	// Sending a report to somebody by name. Recorded with every recipient:
	// "who was this emailed to" is a question an audit exists to answer.
	ActionSend = "report.send"
	// A report explained by a model. Apart from report.read, which the render
	// behind it records too, because "whose numbers left for a provider" is
	// the question a privacy review asks of this one.
	ActionExplain = "report.explain"
	// A chart asked for in words. Only a dataset's fields reach the model,
	// and the question; recorded so "what was sent to a provider" has an
	// answer for this route too.
	ActionAsk    = "dataset.ask"
	ActionResume = "run.resume"
	// A recommended fix made: by Cronos, which changed somebody's database,
	// or by hand, which says somebody did. Recorded with its SQL.
	ActionFixApply = "performance.fix.apply"
)

// Results. Two, because an audit that only records what succeeded answers the
// wrong half of every question anybody asks it.
const (
	Allowed = "allowed"
	Refused = "refused"
)

/*
audit records one action.

The sink is a seam with a discarding default, so a build with nothing plugged
in pays a function call and does nothing. What matters is that the call sites
exist: wiring an audit sink into a product that never emits an event produces a
compliance answer of "we have the capability", which is not an answer.

A failure to record is logged at error and does not fail the request. That is a
choice with a cost either way — a read that happened and was not recorded is
exactly the hole an auditor asks about — and it is made this way because the
alternative is a reporting product that stops serving when a log sink is
unreachable. The error level is what makes it alertable, which is the part that
turns the choice into a decision somebody can act on.
*/
func audit(ctx context.Context, log *slog.Logger, pr principal.Principal,
	action, target, result string, detail map[string]any) {

	sink := extension.Audit()
	if sink == nil {
		return
	}

	// The request id, so an audit entry and the log lines around it are the
	// same story rather than two accounts of it.
	if id := RequestID(ctx); id != "" {
		if detail == nil {
			detail = map[string]any{}
		}
		detail["request"] = id
	}

	event := extension.Event{
		At:        time.Now().UTC(),
		Actor:     actor(pr),
		OrgID:     pr.OrgID,
		ProjectID: pr.ProjectID,
		Action:    action,
		Target:    target,
		Result:    result,
		Detail:    detail,
	}

	// Not the request's context. An audit entry for a request that was
	// cancelled is the entry most worth having, and writing it on a context
	// that has already been cancelled writes nothing.
	if err := sink.Record(context.WithoutCancel(ctx), event); err != nil {
		log.Error("audit not recorded",
			"action", action, "target", target, "actor", event.Actor, "err", err)
	}
}

// actor names who did it, in the terms this deployment has.
//
// A subject is whatever the minting host chose to put in the token — cronos
// never sees their user table — so it may be an id, an email, or a share. It
// is recorded as given rather than resolved, because resolving it would mean
// inventing a mapping we do not have.
func actor(pr principal.Principal) string {
	if pr.Subject == "" {
		return "anonymous"
	}
	return pr.Subject
}

// scopeOf describes the row constraint a read ran under.
//
// The values are included, and that is deliberate: "somebody read a report
// with some scope" answers nothing, and the whole question an audit exists to
// answer is which customer's rows were returned to whom. An audit log holds
// what it must to be an audit log, and is protected accordingly.
func scopeOf(pr principal.Principal) map[string]any {
	if len(pr.Scope) == 0 {
		// Said explicitly rather than omitted. A member reading the whole
		// project and an end customer reading their own rows are different
		// events, and an absent field reads as neither.
		return map[string]any{"scope": "none", "member": pr.Member}
	}
	scope := make(map[string]any, len(pr.Scope))
	for k, v := range pr.Scope {
		scope[k] = v
	}
	return map[string]any{"scope": scope, "member": pr.Member}
}
