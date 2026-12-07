// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Migrate brings the database up to the current schema.

package sql

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

/*
Migrations are the ordered list of changes this store has ever made.

Create-if-absent got the first version off the ground and cannot do anything
else: it adds a table, and it cannot add a column, widen a type, backfill a
value or drop an index. The first time a release needs one of those against a
database that already holds a customer's definitions, there is no path that
does not involve somebody hand-writing SQL on production.

The rules, which are the whole of it:

  - An entry that has shipped is never edited. Its SQL has already run
    somewhere; changing it changes what a new deployment gets and not what an
    old one has, and the two silently diverge.
  - Ids are dense and ascending. A gap means an entry was deleted, which is
    the same divergence by another route.
  - Each runs in a transaction, so a failure halfway leaves the database where
    it started. Both databases this store supports have transactional DDL,
    which is what makes that true and is worth saying out loud because most do
    not.
  - Applying is idempotent by construction: what has run is recorded, and the
    recording happens in the same transaction as the change.
*/
type Migration struct {
	// ID orders them. Dense and ascending, from 1.
	ID int
	// Name is for the operator reading the table, not for the code.
	Name string
	// SQL may hold several statements separated by semicolons, and {{bytes}}
	// where a driver's binary type belongs.
	SQL string
}

// migrations is the list. Append only.
var migrations = []Migration{
	{
		ID:   1,
		Name: "initial schema",
		// The tables as they stood when create-if-absent was the whole story.
		// Still IF NOT EXISTS, which is what lets a database created by that
		// earlier code adopt this one without dropping anything: the first
		// migration runs, finds everything already there, and records itself.
		SQL: schema,
	},
	{
		ID:   2,
		Name: "index runs by age, for pruning",
		// Retention deletes by age, and without this that is a scan of every
		// run ever recorded — on the one table that grows without bound, at
		// the one moment nobody is watching.
		SQL: `
CREATE INDEX IF NOT EXISTS cronos_runs_by_age ON cronos_runs (started_at);`,
	},
	{
		ID:   3,
		Name: "invitations",
		// Adding somebody used to mean choosing their password and telling
		// them what it was, which puts a working credential in a chat message
		// and makes it known to two people from the moment it exists.
		SQL: `
CREATE TABLE IF NOT EXISTS cronos_invitations (
  id          TEXT PRIMARY KEY,
  -- The hash of the secret, never the secret. A backup of this table is a set
  -- of dead strings rather than a set of working invitations, and a read-only
  -- replica is not enough to become somebody else.
  secret_hash TEXT NOT NULL UNIQUE,
  -- Lowercased on the way in, like cronos_users.email, so the uniqueness the
  -- accept relies on means the same thing in both tables.
  email       TEXT NOT NULL,
  name        TEXT NOT NULL DEFAULT '',
  org         TEXT NOT NULL,
  project     TEXT NOT NULL,
  role        TEXT NOT NULL,
  invited_by  TEXT NOT NULL DEFAULT '',
  created_at  TEXT NOT NULL,
  expires_at  TEXT NOT NULL,
  -- Set exactly once, by the UPDATE that spends it. NULL is the whole of
  -- "still usable" as far as concurrency is concerned.
  accepted_at TEXT
);

-- Listing what is outstanding, per project, is the common read.
CREATE INDEX IF NOT EXISTS cronos_invitations_by_project
  ON cronos_invitations (org, project, accepted_at);`,
	}, {
		ID:   4,
		Name: "when an account's sessions were last cut",
		/*
		   A portal token is signed and stateless, so there is no list of
		   sessions to revoke — which meant "sign out everywhere" could not be
		   built, and the interface offered it anyway. One timestamp per account
		   is the whole mechanism: every token minted before it is refused.

		   Its own table rather than a column on cronos_users, for two reasons.
		   Schema() is the concatenation of every migration and a fresh install
		   applies all of it, so a migration that is not idempotent breaks the
		   adoption of an existing database — and ALTER TABLE ADD COLUMN is not
		   idempotent on either driver without writing two dialects of it.

		   And it reads better: cronos_users says who somebody is, and this says
		   something that happened to them.
		*/
		SQL: `
CREATE TABLE IF NOT EXISTS cronos_sessions_cut (
  user_id TEXT PRIMARY KEY,
  -- Rounded up to the next second when written. A token's issue time has
  -- second granularity, so a line drawn inside a second cannot be told from
  -- the sessions minted during that same second.
  at      TEXT NOT NULL
);`,
	},
	{
		ID:   5,
		Name: "second factors",
		/*
		   The portal has rendered a two-factor enrolment wizard since before
		   there was a server to enrol against, and it accepted any six digits.
		   Telling somebody their account has a second factor when it has none
		   is worse than not offering one: they choose a weaker password because
		   they believe something else is guarding it.

		   Two tables. A factor is a secret and its state; a recovery code is a
		   password, one row each, spent by deleting it. Separate because their
		   lifetimes differ — regenerating the codes must not disturb the
		   enrolment, and removing the factor takes the codes with it.
		*/
		SQL: `
CREATE TABLE IF NOT EXISTS cronos_factors (
  user_id TEXT PRIMARY KEY,
  -- The TOTP secret, and a credential: whoever reads it can produce codes for
  -- this account for ever. Returned by no endpoint once enrolment is
  -- confirmed, and never logged.
  secret       TEXT NOT NULL,
  label        TEXT NOT NULL DEFAULT '',
  -- NULL until a real code has been entered. An enrolment offered but never
  -- proved must not count as protection — that is the state the old wizard
  -- left every account in.
  confirmed_at TEXT,
  -- The last step accepted, so one code cannot be used twice inside its thirty
  -- seconds. Without it a code read over a shoulder is usable.
  last_step    INTEGER NOT NULL DEFAULT 0,
  created_at   TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS cronos_recovery_codes (
  user_id   TEXT NOT NULL,
  -- The hash, never the code. A backup of this table is a set of dead strings
  -- rather than a working way into every account that has a second factor.
  code_hash TEXT NOT NULL,
  PRIMARY KEY (user_id, code_hash)
);`,
	},
	{
		ID:   6,
		Name: "platform administrators",
		/*
		   A tier above organisations, for whoever runs the deployment: adding
		   accounts, moving people between projects, seeing which tenants a
		   process serves. Until this there was none, so a fresh install had no
		   way in except the CLI on the machine.

		   Administration only. Nothing here grants access to a project's data —
		   reading a report still needs membership. A platform administrator who
		   could also read every project is one credential away from every
		   customer at once; one who cannot is a control-plane problem, which is
		   bad and is not the same thing.

		   Its own table rather than a column, for the reason migration 4 gives:
		   Schema() is every migration concatenated and a fresh install applies
		   all of it, so ALTER TABLE ADD COLUMN breaks adopting a database that
		   already exists.
		*/
		SQL: `
CREATE TABLE IF NOT EXISTS cronos_platform_admins (
  user_id    TEXT PRIMARY KEY,
  granted_at TEXT NOT NULL,
  -- Who granted it. The audit log has this too; keeping it here means the
  -- answer survives a log rotation, and "who made this person a platform
  -- administrator" is a question asked months later.
  granted_by TEXT NOT NULL DEFAULT ''
);`,
	},
	{
		ID:   7,
		Name: "the first run, recorded once",
		/*
		   /setup is open only while no account exists, and closing it was a
		   mutex in one process. That is enough for the case it was written for
		   — a double-clicked button, two people sent the same URL — and it is
		   not enough for two cronos processes brought up against one empty
		   database before anybody has been given the address. Both would find
		   it empty, and both would create a deployment administrator.

		   One row with a fixed key closes it exactly. The insert happens in the
		   same transaction as the first account, so the second process's
		   transaction violates the primary key and rolls back — no lock, no
		   polling, and the database is the thing that decides, which is the
		   only participant both processes can agree on.

		   It also answers "when was this deployment set up", which is a
		   question somebody asks of a system they inherited.
		*/
		SQL: `
CREATE TABLE IF NOT EXISTS cronos_setup (
  -- Always 1. The table holds one row or none, and which of those it is
  -- is the whole of the state.
  id      INTEGER PRIMARY KEY,
  at      TEXT NOT NULL,
  by_user TEXT NOT NULL DEFAULT ''
);`,
	},
	{
		ID:   8,
		Name: "per-project security policy",
		/*
		   Requiring a second factor of everybody in a project.

		   The portal has shown this switch since before there was anything
		   behind it, over the sample directory, so an administrator could turn
		   on "require two-factor" and nothing whatever would happen. It was
		   gated to sample mode rather than shipped half-built, because the hard
		   part is not the flag: it is what happens to somebody who has no
		   factor, cannot enrol without signing in, and cannot sign in without
		   enrolling.

		   Keyed by organisation and project, like every other row in this
		   store. The panel says "organisation" and cronos's unit of tenancy is
		   the pair — a policy keyed by half of it would apply to projects
		   nobody meant.
		*/
		SQL: `
CREATE TABLE IF NOT EXISTS cronos_policies (
  org       TEXT NOT NULL,
  project   TEXT NOT NULL,
  -- Everybody signing in here needs a second factor. Somebody who has none
  -- still signs in — to a session that can reach the enrolment endpoints and
  -- nothing else — because the alternative locks a team out of its own
  -- reporting on the afternoon somebody turns this on.
  require_two_factor BOOLEAN NOT NULL DEFAULT FALSE,
  updated_at TEXT NOT NULL,
  updated_by TEXT NOT NULL DEFAULT '',
  PRIMARY KEY (org, project)
);`,
	},
	{
		ID:   9,
		Name: "the tenancy a first run named",
		/*
		   What a deployment calls itself, once somebody has told it.

		   /setup adopted a name in memory and nowhere else, so the deployment
		   forgot it on the next restart. The store had already been re-keyed to
		   the new tenancy, and the process came back believing it served the
		   configured one — which meant an empty store for its tenant, the
		   definitions directory adopted a second time under the old name, and
		   an administrator whose token said acme/finance reading "you do not
		   have access to this project" on a deployment that had been working
		   ten seconds earlier.

		   Every deployment set up through the browser broke on its first
		   restart. Nothing caught it because nothing restarted one: every check
		   here set a deployment up and then used it.

		   One row or none, like cronos_setup beside it. A separate table rather
		   than two columns on that one because migrations are append-only and
		   every one of them has to be idempotent — ALTER TABLE ADD COLUMN is
		   not, since Schema() is the concatenation of all of them.
		*/
		SQL: `
CREATE TABLE IF NOT EXISTS cronos_tenancy (
  -- Always 1. The table holds one row or none, and which of those it is is
  -- the whole of the state.
  id      INTEGER PRIMARY KEY,
  org     TEXT NOT NULL,
  project TEXT NOT NULL,
  at      TEXT NOT NULL
);`,
	},
	{
		ID:   10,
		Name: "password resets",
		/*
		   A forgotten password had no way back.

		   cronos-user creates accounts and will not reset one, on the correct
		   reasoning that resetting somebody else's password to grant them a
		   permission would lock its owner out to let them in. Which left the
		   recovery path for the commonest support request in software as: shell
		   on the server, a psql prompt, and a bcrypt hash written by hand.

		   Its own table beside cronos_invitations rather than columns on it,
		   because they are different things with different lifetimes and
		   because migrations are append-only — ALTER TABLE ADD COLUMN is not
		   idempotent, and Schema() is the concatenation of all of them.
		*/
		SQL: `
CREATE TABLE IF NOT EXISTS cronos_password_resets (
  id          TEXT PRIMARY KEY,
  -- The account, resolved once when the reset is asked for. Resolving it again
  -- at redemption would let an address that changed in between point the reset
  -- at somebody else.
  user_id     TEXT NOT NULL,
  -- The hash of the secret, never the secret — the same rule as invitations. A
  -- backup of this table is a set of dead strings rather than an hour's worth
  -- of working keys to every account in it.
  secret_hash TEXT NOT NULL UNIQUE,
  -- As it was when asked for, for the audit line. Never used to find the
  -- account.
  email       TEXT NOT NULL,
  created_at  TEXT NOT NULL,
  expires_at  TEXT NOT NULL,
  -- Set exactly once, and what makes the link single-use.
  used_at     TEXT
);

-- Asked in two places: pruning by age, and refusing to flood one account with
-- links because somebody is holding down a button on the sign-in page.
CREATE INDEX IF NOT EXISTS cronos_password_resets_by_user
  ON cronos_password_resets (user_id, created_at);`,
	},
	{
		ID:   11,
		Name: "groups, report grants and per-person row scope",
		/*
		   Who may open which report, and which rows they read inside it.

		   Until now a project role decided both: any viewer could open every
		   report in the project, and every member was exempt from row scope. That
		   is the right model for a team who all see the same numbers and the
		   wrong one for a finance department where a regional manager should read
		   their own region and nobody else's.

		   Four tables rather than columns on cronos_users, because migrations are
		   append-only and every one has to be idempotent — Schema() is the
		   concatenation of all of them, and ALTER TABLE ADD COLUMN is not.

		   Grants are absent by default and that is deliberate. A report nobody
		   has granted stays readable by the project, so an upgrade changes
		   nothing; it becomes restricted the moment it has its first grant. The
		   alternative — closed until granted — makes an upgrade an outage for
		   every report in every deployment, which is not a thing to do to
		   somebody at 06:00 for a feature they did not ask for.
		*/
		SQL: `
CREATE TABLE IF NOT EXISTS cronos_groups (
  id         TEXT PRIMARY KEY,
  org        TEXT NOT NULL,
  project    TEXT NOT NULL,
  name       TEXT NOT NULL,
  -- The row scope every member reads through, as a JSON object. '{}' is a
  -- group that grants access to reports without confining any rows, which is
  -- the ordinary case for a team that shares one view of the data.
  scope      TEXT NOT NULL DEFAULT '{}',
  created_at TEXT NOT NULL,
  -- One name per project. Two groups called "finance" in one project is an
  -- ambiguity every grant referring to either would inherit.
  UNIQUE (org, project, name)
);

CREATE TABLE IF NOT EXISTS cronos_group_members (
  group_id TEXT NOT NULL,
  user_id  TEXT NOT NULL,
  added_at TEXT NOT NULL,
  PRIMARY KEY (group_id, user_id)
);

-- Resolving a principal reads this by user, which the primary key above cannot
-- serve: it leads with group_id, and every sign-in would scan.
CREATE INDEX IF NOT EXISTS cronos_group_members_by_user
  ON cronos_group_members (user_id);

CREATE TABLE IF NOT EXISTS cronos_report_grants (
  org        TEXT NOT NULL,
  project    TEXT NOT NULL,
  report     TEXT NOT NULL,
  -- 'user' or 'group'. Kept in the key so one person may be granted directly
  -- and through a group without the two colliding.
  kind       TEXT NOT NULL,
  subject    TEXT NOT NULL,
  granted_at TEXT NOT NULL,
  -- Who did it. A grant is a permission somebody gave, and an audit that
  -- cannot say who gave it answers half the question.
  granted_by TEXT NOT NULL,
  PRIMARY KEY (org, project, report, kind, subject)
);

CREATE TABLE IF NOT EXISTS cronos_user_scopes (
  user_id TEXT PRIMARY KEY,
  -- Overrides whatever the person's groups would give them, rather than
  -- merging with it. Two sources for one answer is how somebody ends up
  -- reading a region nobody meant to grant.
  scope   TEXT NOT NULL DEFAULT '{}',
  set_at  TEXT NOT NULL,
  set_by  TEXT NOT NULL
);`,
	},
	{
		ID:   12,
		Name: "organization roles",
		/*
		   Who administers an organization, as opposed to a project.

		   principal has had org roles since the beginning and nothing ever set
		   one, so CanAdminOrg was always false and the promotion in
		   effective() never fired. docs/tenancy.md described the capability
		   anyway: an org owner or admin may enter any project in their
		   organization without a project membership, which is what a support
		   engineer needs at 06:00 and what every product that lacks it grows a
		   back door instead of.

		   A table rather than a column on cronos_users, because the grant
		   belongs to a person and an organization, and a user row belongs to a
		   person and a project. The same person administering two
		   organizations is a row each; a column would make it a column each.

		   Granted out of band, by a platform administrator, and never by
		   anything the holder sends. The role enters every project in the
		   organization, so a claim that could set it would be a claim that
		   grants administration of everything the organization owns.
		*/
		SQL: `
CREATE TABLE IF NOT EXISTS cronos_org_roles (
  org        TEXT NOT NULL,
  user_id    TEXT NOT NULL,
  -- owner, admin or member. Checked in Go rather than by the database: both
  -- databases spell a CHECK constraint differently, and the list is one this
  -- code owns.
  role       TEXT NOT NULL,
  granted_at TEXT NOT NULL,
  -- Who granted it. The audit log has this too; keeping it here means the
  -- answer survives a log rotation.
  granted_by TEXT NOT NULL DEFAULT '',
  PRIMARY KEY (org, user_id)
);`,
	},
	{
		ID:   13,
		Name: "project memberships",
		/*
		   Which projects a person belongs to, as opposed to the one they were
		   created in.

		   cronos_users holds an org, a project and a role, and its email is
		   unique across the deployment — so somebody who works in two projects
		   needs two accounts with two addresses, which is a workaround an
		   administrator invents and then maintains. identity.User said as much
		   and deferred it: "a person in several projects needs a picker and a
		   membership table, and inventing half of that would be worse than not
		   having it."

		   This is the table. The row on cronos_users stays and keeps meaning
		   what it meant — where the account was created, and where a session
		   starts — because dropping a column that every sign-in reads is a
		   migration that has to be right the first time, and this one does not
		   have to be.

		   Backfilled from those rows, so a deployment that upgrades has every
		   account already a member of the project it was in. Without that the
		   first sign-in after an upgrade offers nobody anywhere to go.

		   The role is per membership. An editor in one project and a viewer in
		   another is the ordinary case, and a single role on the account would
		   make the wider of the two apply everywhere.
		*/
		SQL: `
CREATE TABLE IF NOT EXISTS cronos_memberships (
  user_id    TEXT NOT NULL,
  org        TEXT NOT NULL,
  project    TEXT NOT NULL,
  -- admin, editor or viewer. Checked in Go, like the org roles above.
  role       TEXT NOT NULL,
  granted_at TEXT NOT NULL,
  granted_by TEXT NOT NULL DEFAULT '',
  PRIMARY KEY (user_id, org, project)
);
INSERT INTO cronos_memberships (user_id, org, project, role, granted_at, granted_by)
SELECT id, org, project, role, created_at, 'upgrade' FROM cronos_users;`,
	},
	{
		ID:   14,
		Name: "project secrets",
		/*
		   The secrets a project's people store through the portal: a Mapbox
		   token, a warehouse password.

		   Sealed before they arrive — see secret.Sealer — so this table holds
		   ciphertext bound to its own org, project and name, and a dump of it is
		   a dump of nothing without CRONOS_SECRETS_KEY. There is deliberately no
		   column a value could be read back from in the clear, and no API that
		   returns one: a secret is written, used and replaced, never shown.
		*/
		SQL: `
CREATE TABLE IF NOT EXISTS cronos_secrets (
  org        TEXT NOT NULL,
  project    TEXT NOT NULL,
  name       TEXT NOT NULL,
  sealed     {{bytes}} NOT NULL,
  updated_at TEXT NOT NULL,
  -- Who set it. The value is not an audit trail; who changed a password and
  -- when is.
  updated_by TEXT NOT NULL,
  PRIMARY KEY (org, project, name)
);`,
	},
	{
		ID:   15,
		Name: "a delivered document's digest",
		/*
		   The SHA-256 of each document as it was handed to its channel.

		   Its own table rather than a column, for the reason migration 4
		   gives. A delivery recorded before this has no row here: nothing was
		   hashed then, and a digest made up afterwards would be a claim
		   nobody checked.
		*/
		SQL: `
CREATE TABLE IF NOT EXISTS cronos_delivery_digests (
  run_id    TEXT NOT NULL,
  recipient TEXT NOT NULL,
  channel   TEXT NOT NULL,
  sha256    TEXT NOT NULL,
  PRIMARY KEY (run_id, recipient, channel)
);`,
	},
	{
		ID:   16,
		Name: "workers",
		/*
		   The machines outside the platform that serve projects to their
		   viewers, and which projects each serves at which address.

		   Credentials as hashes only. The enrollment token is shown once to
		   the administrator who adds a worker and the key once to the worker
		   that enrolls; neither can be read back from here. The host is not
		   unique, because two workers may answer one project's address, and
		   the rule that an address answers for one project spans rows, so it
		   is held by fleet rather than by an index.
		*/
		SQL: `
CREATE TABLE IF NOT EXISTS cronos_workers (
  id             TEXT PRIMARY KEY,
  name           TEXT NOT NULL UNIQUE,
  created_at     TEXT NOT NULL,
  created_by     TEXT NOT NULL,
  enroll_hash    TEXT UNIQUE,
  enroll_expires TEXT,
  key_hash       TEXT UNIQUE,
  last_seen      TEXT,
  version        TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS cronos_worker_serves (
  worker_id TEXT NOT NULL,
  org       TEXT NOT NULL,
  project   TEXT NOT NULL,
  host      TEXT NOT NULL DEFAULT '',
  PRIMARY KEY (worker_id, org, project)
);
CREATE INDEX IF NOT EXISTS cronos_worker_serves_host ON cronos_worker_serves (host);`,
	},
	{
		ID:   17,
		Name: "query workload",
		/*
		   What the queries behind reports cost, by the hour.

		   One row per statement shape, source, report, block and caller per
		   hour, summed: never one per execution. b0…b13 are the latency
		   histogram, one column per bucket in workload.Bounds and one above,
		   so a week's percentile is a sum of columns rather than a scan of
		   runs. The statement text is stored once, normalized, and holds no
		   value any report was asked about.
		*/
		SQL: `
CREATE TABLE IF NOT EXISTS cronos_query_rollups (
  org         TEXT NOT NULL,
  project     TEXT NOT NULL,
  source      TEXT NOT NULL,
  fingerprint TEXT NOT NULL,
  report      TEXT NOT NULL DEFAULT '',
  block       TEXT NOT NULL DEFAULT '',
  origin      TEXT NOT NULL,
  hour        TEXT NOT NULL,
  runs        BIGINT NOT NULL DEFAULT 0,
  failures    BIGINT NOT NULL DEFAULT 0,
  timeouts    BIGINT NOT NULL DEFAULT 0,
  capped      BIGINT NOT NULL DEFAULT 0,
  row_count   BIGINT NOT NULL DEFAULT 0,
  total_ms    DOUBLE PRECISION NOT NULL DEFAULT 0,
  max_ms      DOUBLE PRECISION NOT NULL DEFAULT 0,
  b0          BIGINT NOT NULL DEFAULT 0,
  b1          BIGINT NOT NULL DEFAULT 0,
  b2          BIGINT NOT NULL DEFAULT 0,
  b3          BIGINT NOT NULL DEFAULT 0,
  b4          BIGINT NOT NULL DEFAULT 0,
  b5          BIGINT NOT NULL DEFAULT 0,
  b6          BIGINT NOT NULL DEFAULT 0,
  b7          BIGINT NOT NULL DEFAULT 0,
  b8          BIGINT NOT NULL DEFAULT 0,
  b9          BIGINT NOT NULL DEFAULT 0,
  b10         BIGINT NOT NULL DEFAULT 0,
  b11         BIGINT NOT NULL DEFAULT 0,
  b12         BIGINT NOT NULL DEFAULT 0,
  b13         BIGINT NOT NULL DEFAULT 0,
  PRIMARY KEY (org, project, source, fingerprint, report, block, origin, hour)
);
-- Reading an organization's window, and pruning by age.
CREATE INDEX IF NOT EXISTS cronos_query_rollups_by_hour ON cronos_query_rollups (org, hour);
CREATE INDEX IF NOT EXISTS cronos_query_rollups_by_age ON cronos_query_rollups (hour);

CREATE TABLE IF NOT EXISTS cronos_query_statements (
  org         TEXT NOT NULL,
  project     TEXT NOT NULL,
  source      TEXT NOT NULL,
  fingerprint TEXT NOT NULL,
  driver      TEXT NOT NULL DEFAULT '',
  statement   TEXT NOT NULL,
  first_seen  TEXT NOT NULL,
  last_seen   TEXT NOT NULL,
  PRIMARY KEY (org, project, source, fingerprint)
);`,
	},
	{
		ID:   18,
		Name: "query plans",
		/*
		   The latest plan read for each statement a report ran slowly.

		   One row per statement and source, replaced each time it is read
		   again. The body is the inspection as JSON: plan nodes with their
		   conditions normalized, and the catalogue of the tables they read
		   — sizes, keys, indexes and column types. Never a row of data, and
		   never the arguments the statement ran with.
		*/
		SQL: `
CREATE TABLE IF NOT EXISTS cronos_query_plans (
  org         TEXT NOT NULL,
  project     TEXT NOT NULL,
  source      TEXT NOT NULL,
  fingerprint TEXT NOT NULL,
  read_at     TEXT NOT NULL,
  body        TEXT NOT NULL,
  PRIMARY KEY (org, project, source, fingerprint)
);
CREATE INDEX IF NOT EXISTS cronos_query_plans_by_age ON cronos_query_plans (read_at);`,
	},
	{
		ID:   19,
		Name: "applied fixes",
		/*
		   Fixes that were made, by Cronos or by hand, and what their
		   statements ran in the hour before, to measure them against.

		   One row per recommendation, replaced if it is made again. The body
		   is the fix as JSON: its SQL, the projects and statements it was
		   for, its status, and per-statement hourly counts. Never a row of
		   data or a statement's arguments.
		*/
		SQL: `
CREATE TABLE IF NOT EXISTS cronos_applied_fixes (
  org        TEXT NOT NULL,
  id         TEXT NOT NULL,
  applied_at TEXT NOT NULL,
  body       TEXT NOT NULL,
  PRIMARY KEY (org, id)
);`,
	},
	{
		ID:   20,
		Name: "worker jobs",
		/*
		   Queries the platform asks a worker to run against a source only
		   that worker reaches, and their answers.

		   In the store rather than in memory because the worker's long poll
		   and the request waiting on the answer can land on two different
		   replicas. A row lives for seconds: the asker deletes it when the
		   answer arrives or it gives up, and anything older than a few
		   minutes is swept. The body holds compiled SQL and its arguments,
		   never a credential.
		*/
		SQL: `
CREATE TABLE IF NOT EXISTS cronos_worker_jobs (
  id         TEXT PRIMARY KEY,
  worker_id  TEXT NOT NULL,
  state      TEXT NOT NULL,
  body       TEXT NOT NULL,
  answer     TEXT,
  created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS cronos_worker_jobs_queue ON cronos_worker_jobs (worker_id, state);`,
	},
	{
		ID:   21,
		Name: "updates",
		/*
		   What Platform › Updates keeps: the policy, the last look at the
		   release feed and a rollout in progress, as small JSON documents
		   under a key, with a revision so two replicas cannot both claim the
		   next step of a rollout; the history of what happened to the
		   deployment's version; and every server's own heartbeat, which is
		   how a rollout knows who is on which version and whether the one it
		   just moved came back.

		   New tables only, like every migration before it: a build that has
		   never heard of updating itself keeps serving beside one that has.
		*/
		SQL: `
CREATE TABLE IF NOT EXISTS cronos_update_state (
  key        TEXT PRIMARY KEY,
  body       TEXT NOT NULL,
  revision   INTEGER NOT NULL,
  updated_at TEXT NOT NULL,
  updated_by TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS cronos_update_events (
  id           TEXT PRIMARY KEY,
  at           TEXT NOT NULL,
  from_version TEXT NOT NULL,
  to_version   TEXT NOT NULL,
  outcome      TEXT NOT NULL,
  by_whom      TEXT NOT NULL,
  detail       TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS cronos_update_events_at ON cronos_update_events (at);
CREATE TABLE IF NOT EXISTS cronos_instances (
  id         TEXT PRIMARY KEY,
  host       TEXT NOT NULL,
  version    TEXT NOT NULL,
  how        TEXT NOT NULL,
  started_at TEXT NOT NULL,
  seen_at    TEXT NOT NULL,
  state      TEXT NOT NULL
);`,
	},
	{
		ID:   22,
		Name: "why a server went back",
		/*
		   A new release that cannot start goes back to the one before it,
		   and the server it went back to says why in its heartbeat — that
		   reason is what stops the rollout and what the console shows. Its
		   own table rather than a column on cronos_instances, for the reason
		   migration 4 gives.
		*/
		SQL: `
CREATE TABLE IF NOT EXISTS cronos_instance_details (
  id     TEXT PRIMARY KEY,
  detail TEXT NOT NULL
);`,
	},
}

// migrationTable records what has run. Created outside the ordered list,
// because it is what the ordered list is read against.
const migrationTable = `
CREATE TABLE IF NOT EXISTS cronos_schema_migrations (
  id         INTEGER PRIMARY KEY,
  name       TEXT NOT NULL,
  applied_at TEXT NOT NULL
)`

/*
Migrate brings the database up to the current schema.

Forward only. There is no down migration and there will not be one: rolling a
schema backwards on a database holding a customer's data is a decision made
with a backup and a maintenance window, not by a process that just started and
found a number it did not recognise.

A database ahead of this binary is refused rather than used. Two versions
running against one database is an ordinary state during a deploy, but a new
one that has already added a column and an old one that writes without it is
how a row goes missing a field nobody notices for a week.
*/
func (s *Store) Migrate(ctx context.Context) error {
	/*
	   One instance migrates at a time, and the others wait.

	   Every migration already runs in its own transaction, which makes each one
	   all-or-nothing and does nothing about two processes doing it at once —
	   and two processes starting at once is precisely what a rolling deploy is.
	   Four instances against a fresh Postgres left three unable to start:

	     sql: recording migrations: ERROR: duplicate key value violates unique
	     constraint "pg_type_typname_nsp_index"

	   from the very first statement, because `CREATE TABLE IF NOT EXISTS` is
	   not concurrency-safe in Postgres: two sessions both pass the existence
	   check and one loses the race in the catalogue. An orchestrator retries,
	   so a deployment converges — after a CrashLoopBackOff on every deploy that
	   carries a migration, which is the kind of noise that trains people to
	   ignore a restarting pod.

	   Held across the whole function rather than per migration, so the read of
	   what has been applied is inside it too. Without that an instance could
	   see nine applied, wait for the lock, and then apply the tenth a second
	   time.
	*/
	unlock, err := s.lockMigrations(ctx)
	if err != nil {
		return err
	}
	defer unlock()

	if _, err := s.db.ExecContext(ctx, migrationTable); err != nil {
		return fmt.Errorf("sql: recording migrations: %w", err)
	}

	applied, err := s.applied(ctx)
	if err != nil {
		return err
	}
	if latest(applied) > last(migrations) {
		return fmt.Errorf(
			"sql: this database is at schema %d and this build only knows %d — "+
				"it was migrated by a newer cronos",
			latest(applied), last(migrations))
	}

	for _, m := range migrations {
		if applied[m.ID] {
			continue
		}
		if err := s.apply(ctx, m); err != nil {
			return err
		}
	}
	return nil
}

// applied reads which ids have run.
func (s *Store) applied(ctx context.Context) (map[int]bool, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id FROM cronos_schema_migrations")
	if err != nil {
		return nil, fmt.Errorf("sql: reading applied migrations: %w", err)
	}
	defer rows.Close()

	out := map[int]bool{}
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	return out, rows.Err()
}

// apply runs one migration and records it, both or neither.
func (s *Store) apply(ctx context.Context, m Migration) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck // committed below; this is the failure path

	for _, stmt := range statements(Substitute(m.SQL, s.driver)) {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("sql: migration %d (%s): %w", m.ID, m.Name, err)
		}
	}

	// In the same transaction as the change it describes. Recorded separately
	// and a crash between the two leaves a migration that has run and does not
	// say so, which runs again on the next start.
	if _, err := tx.ExecContext(ctx, s.sql(
		"INSERT INTO cronos_schema_migrations (id, name, applied_at) VALUES (?, ?, ?)"),
		m.ID, m.Name, s.now().UTC().Format(time.RFC3339)); err != nil {
		return fmt.Errorf("sql: recording migration %d: %w", m.ID, err)
	}
	return tx.Commit()
}

// Forget drops the record of what has been applied, leaving the tables.
//
// Only a test wants this: it is the shape a database has when it was created
// by the version that had no migration table, and adopting one of those is the
// upgrade every existing deployment performs exactly once.
func (s *Store) Forget(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM cronos_schema_migrations")
	return err
}

// SchemaVersion is what the database is at, for a readiness check to report.
func (s *Store) SchemaVersion(ctx context.Context) (int, error) {
	var at sql.NullInt64
	err := s.db.QueryRowContext(ctx, "SELECT MAX(id) FROM cronos_schema_migrations").Scan(&at)
	if err != nil {
		return 0, err
	}
	return int(at.Int64), nil
}

// Wanted is the schema version this build expects. Compared against
// SchemaVersion, it is the difference between "starting" and "started".
func Wanted() int { return last(migrations) }

// statements splits a migration into the commands it is made of.
//
// Comments first, then the split. A semicolon inside a comment is not a
// statement boundary, and splitting before stripping turns the rest of that
// comment into SQL — which fails with a syntax error naming a word from an
// English sentence and takes a while to recognise as such.
func statements(sqlText string) []string {
	var out []string
	for _, stmt := range strings.Split(stripComments(sqlText), ";") {
		if strings.TrimSpace(stmt) != "" {
			out = append(out, stmt)
		}
	}
	return out
}

func latest(applied map[int]bool) int {
	var at int
	for id := range applied {
		if id > at {
			at = id
		}
	}
	return at
}

func last(ms []Migration) int {
	if len(ms) == 0 {
		return 0
	}
	return ms[len(ms)-1].ID
}

/*
migrationLock is the advisory lock every instance takes before migrating.

An arbitrary constant, and it only has to be the same one in every build: a
Postgres advisory lock is a number in a namespace shared by the whole database,
so the only real requirement is that nothing else picks it. This is "cronosdb"
in ASCII, which nothing else will.
*/
const migrationLock = 0x63726F6E6F736462

// migrationWait bounds how long to wait for another instance to finish.
//
// Generous, because a large migration on a large table legitimately takes
// minutes and an instance that gave up would be the second failure. Bounded,
// because an instance that waits for ever on a lock somebody left behind never
// reports anything at all, and a readiness probe that hangs is harder to
// diagnose than one that fails with a sentence.
const migrationWait = 5 * time.Minute

/*
lockMigrations serialises startup against the database itself.

Postgres only. SQLite is one file with one writer, and a deployment on it is one
process by construction — there is nothing to serialise against and no advisory
lock to do it with.

The lock is taken on a connection of its own, because a session advisory lock
belongs to the session: taken through the pool it could be released on a
different connection, or never, depending on which one the pool handed back.
Closing that connection releases it too, which is what makes the returned
function safe to call after an error.
*/
func (s *Store) lockMigrations(ctx context.Context) (func(), error) {
	if s.driver != "postgres" && s.driver != "pgx" {
		return func() {}, nil
	}

	conn, err := s.db.Conn(ctx)
	if err != nil {
		return nil, fmt.Errorf("sql: connecting to migrate: %w", err)
	}

	waiting, cancel := context.WithTimeout(ctx, migrationWait)
	defer cancel()

	if _, err := conn.ExecContext(waiting, "SELECT pg_advisory_lock($1)", int64(migrationLock)); err != nil {
		conn.Close() //nolint:errcheck // the error below is the one worth reporting
		return nil, fmt.Errorf(
			"sql: waited %s for another instance to finish migrating: %w", migrationWait, err)
	}

	return func() {
		// Not the caller's context: it may already be cancelled by whatever
		// made migration stop, and releasing the lock is the one thing that
		// must still happen. Closing the connection would release it anyway;
		// this makes it prompt and says so out loud in the query log.
		release, done := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer done()
		_, _ = conn.ExecContext(release, "SELECT pg_advisory_unlock($1)", int64(migrationLock))
		conn.Close() //nolint:errcheck // released above, and closing releases it regardless
	}, nil
}
