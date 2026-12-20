// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Deps and Routes: everything the HTTP surface is given, and the mux it is
// served from.

package api

import (
	"log/slog"
	"net/http"

	"github.com/gsoultan/cronos/internal/app/publish"
	"github.com/gsoultan/cronos/internal/extension"
	"github.com/gsoultan/cronos/internal/platform/token"
)

/*
Deps is everything the HTTP surface can be given.

A struct rather than an argument list. It reached sixteen positional
parameters, ten of which were nil at the only caller that did not want them,
and the failure mode of that shape is silent: two adjacent interfaces of the
same kind swapped by a hand that miscounted commas, compiling cleanly and
serving the wrong thing.

Almost every field is optional, and absent means the routes it would have
served are not mounted at all rather than mounted and refusing. A read-only
server is a legitimate deployment, and an endpoint that exists only to say no
is one somebody will spend an afternoon probing.
*/
type Deps struct {
	/*
	   Projects resolves the runtime a request acts in — its definitions, its
	   connections, and the things that read them.

	   A port rather than five fields, because they must never be mixed: a
	   report resolved from one project and run against another's warehouse is
	   one customer's numbers on another customer's screen. api.One is the
	   single-project deployment every one of these was before, and it checks
	   the caller belongs to it rather than assuming the narrowness of the
	   deployment does that.
	*/
	Projects Projects
	Signer   *token.Signer
	// EmbedSigner mints and verifies embed tokens, with the key a host
	// application is given. Absent, they are signed with Signer — which is a
	// host holding the key to the portal; see token.Signer.For.
	EmbedSigner *token.Signer

	Origins []string
	Log     *slog.Logger

	// Publish and Store are the management API. Publish resolves the caller's
	// own project: each has its own datasets to check a report against.
	Publish Publishing
	Store   publish.Store
	Admin   *AdminKey

	Runs History
	// Workload is what report queries cost, for the performance pages. Nil
	// where there is no database store to keep it in.
	Workload Workload
	// Plans is how the database planned each slow statement. Nil like
	// Workload, and for the same reason.
	Plans Plans
	// Advice is what to change, worked out from both. Nil like Workload.
	Advice Advisor
	// Fixes makes a recommended fix and measures it after. Nil like Workload.
	Fixes Fixes
	// Speeds is how long one report takes to open. Nil like Workload.
	Speeds Speeds
	// Recommends finds one recommendation, and Advises writes its paragraph
	// with the deployment's model. The route needs both.
	Recommends Recommending
	Advises    Advising
	Users      Users
	Shares     Sharing
	// Channels are the ways this deployment can deliver something, so an
	// interface offers what exists rather than what the format supports.
	Channels []string
	// Explains says in plain language what a report shows, with a model the
	// deployment configured. Absent, the route is not mounted and the
	// catalogue tells the portal not to offer it.
	Explains Explaining
	// Sends delivers one report now, to people somebody names. Absent, the
	// share panel's Send tab has nothing behind it — which is what it had
	// since it was drawn.
	Sends Sending
	// Directory records people an identity provider vouched for, so they can
	// be seen on the People page and disabled there like anybody else.
	Directory Directory
	// Roster is who has access. Absent, the People endpoints are not mounted
	// and a deployment manages accounts with the CLI, which is where they were
	// managed before this existed.
	Roster Roster
	// Factors is second factors. Absent — a file-backed deployment — sign-in
	// is the password alone, because there is nowhere to record one.
	Factors Factors
	// Platform administers the deployment across tenants. Absent for a
	// file-backed deployment, which has no accounts to administer.
	Platform Platform
	// Fleet is the platform's workers. Absent for a file-backed deployment,
	// which has nowhere to keep them.
	Fleet Fleet
	// Updates is Platform › Updates. Absent for a file-backed deployment,
	// which has no store to keep the policy and history in.
	Updates Updates
	// Snapshots is what a worker is sent for an organization it serves.
	Snapshots Snapshotter
	// Jobs hands workers the queries for sources only they reach.
	Jobs Relayer
	// ViewOnly is a worker's organization process: viewers sign in and read,
	// and everything the platform manages is refused. See ViewOnly.
	ViewOnly bool
	// OrgProjects answers which projects an organization has, for an
	// administrator entering one they are not a member of.
	OrgProjects OrgProjects
	// Affiliations answers which organizations an account belongs to, for
	// the organization switcher. Nil without a records store.
	Affiliations Affiliations
	// OrgRoster lists an organization's people across its projects, for its
	// owners and admins. Nil without a records store.
	OrgRoster OrgRoster
	// Memberships lets an administrator add an account that already exists to
	// their project. Nil without a records store.
	Memberships Memberships
	// Policies is what a project requires of the people in it — today, whether
	// everybody needs a second factor.
	Policies Policies
	// Secrets are what a project's editors store: tile keys, warehouse
	// passwords. Absent without a records store, which has nowhere to keep
	// them.
	Secrets Secrets
	// Accounts counts them, for the first-run check.
	Accounts Accounts
	// Invitations holds places for people who have not arrived. Absent — a
	// file-backed deployment — adding somebody still means choosing their
	// password, because there is nowhere to record the invitation.
	Invitations Invitations
	// Post delivers one. Absent where no mail server is configured, in which
	// case the invite path is refused rather than quietly downgraded.
	Post Postman
	// Portal is where the portal is served, for the link in the email. There
	// is nothing to put in an invitation without it.
	Portal string
	// Script is the built embed element, served to host pages. Absent — a
	// binary built without scripts/embed-bundle.sh — the route is not mounted.
	Script []byte
	// Tiles is the deployment's own map tile server, served under /v1/tiles
	// for maps drawn with provider: self-hosted. Nil, the route is not
	// mounted.
	Tiles Tiles

	// Org and Project are the single tenant this process serves. The store is
	// multi-tenant; the process is not, and the read fallback is gated on
	// these because a directory is not multi-tenant either.
	Org     string
	Project string

	// Ready are the dependencies a readiness probe asks. Empty means the probe
	// answers ok, which is honest for a deployment with nothing to ask.
	Ready []Check
	// Metrics counts what is served. Absent, nothing is counted and /v1/metrics
	// is not mounted — a deployment that scrapes nothing should not be serving
	// an endpoint that lists its routes and their volumes.
	Metrics *Metrics
	/*
	   MetricsElsewhere keeps /v1/metrics off this mux.

	   For a deployment serving them on an address of its own — see
	   CRONOS_METRICS_ADDR. The counting still happens either way; this decides
	   only whether the public API is where anybody can read it.
	*/
	MetricsElsewhere bool

	// BehindProxy says something in front terminates the connection, so the
	// caller's address arrives in X-Forwarded-For. Off by default: reading it
	// with no proxy in front keys every rate limit by a value the caller
	// chooses, which is not a limit.
	BehindProxy bool
}

/*
The rates, which are a judgement rather than a calculation.

Each is generous enough that an office behind one address does not notice, and
small enough that a script does. They are per instance and per address, which
is the honest scope: a deployment behind several needs the limit at its edge
too, and what this one buys is that a single instance cannot be walked through
on its own.
*/
var (
	// Sign-in: five a minute, ten at once. A person mistyping a password three
	// times in a row is ordinary; three hundred attempts is not a person.
	signInRate, signInBurst = 5.0 / 60, 10.0
	// The second step gets its own, and a looser one. Guessing six digits is
	// hopeless at any rate a person would tolerate, and the person is the one
	// retrying after an expired code or a drifting phone clock.
	codeRate, codeBurst = 10.0 / 60, 20.0
	// Opening a share: the id is the credential and there is no other, so this
	// is what stands between the id space and somebody enumerating it. Thirty
	// a minute is more than any reader needs and far less than a script wants.
	shareRate, shareBurst = 30.0 / 60, 20.0
	// Rendering: each one executes SQL against somebody else's warehouse,
	// where the cost of a request is not ours to spend. Per token rather than
	// per address — see Limited — so this is what one reader may do, not what
	// everyone behind one NAT may do between them. Twenty a second sustained
	// is far above anybody clicking and far below a loop.
	renderRate, renderBurst = 20.0, 120.0
	// Map tiles: a map opening on a large screen asks for forty at once,
	// at twice the density, and a reader panning asks for a column more at
	// a time.
	tileRate, tileBurst = 60.0, 400.0
	// Explaining: each one is a render and a paid call to somebody else's
	// model. Per token like a render, and far tighter — six a minute is a
	// reader asking follow-ups, and ten at once is a panel opened on a report
	// with every block explained.
	explainRate, explainBurst = 6.0 / 60, 10.0
)

// Routes builds the HTTP surface.
//
// Every route is behind a token, with one exception that earns it: opening a
// share, where the id is the credential and the recipient has no account here.
// There is no other unauthenticated read of a definition, not even its name —
// a report's existence is information about our customer's business.
func Routes(d Deps) http.Handler {
	embedSigner := d.EmbedSigner
	if embedSigner == nil && d.Signer != nil {
		embedSigner = d.Signer.For(token.Embed)
	}
	embed := NewEmbed(d.Projects, embedSigner, d.Log)
	if rv, ok := d.Shares.(Revocations); ok {
		embed = embed.WithRevocations(rv)
	}
	author := NewAuthor(d.Signer, d.Admin)
	// A portal token is checked against the account it names, so disabling
	// somebody takes effect on their next request rather than in eight hours.
	if standing, ok := d.Roster.(Standing); ok {
		author = author.WithStanding(standing)
	}
	// And against the scope somebody confined them to, resolved on that same
	// cached lookup rather than minted into the token — see Author.moment.
	if confining, ok := d.Roster.(Confining); ok {
		author = author.WithConfinement(confining)
	}

	// One limiter per concern, shared by the routes that serve it: an embed
	// render and a portal render cost the same warehouse the same, so they
	// draw on one allowance rather than two that add up to twice the limit.
	renders := NewLimit(renderRate, renderBurst)
	limited := func(h http.Handler, l *Limit, message string) http.Handler {
		return NewLimited(h, l, message).BehindProxy(d.BehindProxy)
	}
	// Renders are keyed by the token, so one reader's loop does not throttle
	// the colleague sitting next to them.
	perReader := func(h http.Handler) http.Handler {
		return NewLimited(h, renders, "Too many requests. Try again shortly.").
			BehindProxy(d.BehindProxy).By(ByBearer)
	}

	mux := http.NewServeMux()
	mux.Handle("/v1/embed/reports/{name}", perReader(embed))
	// The part of a large map an embedded reader has in view. The same checks
	// and the same allowance as the render it belongs to: a view is a render
	// of less of the world.
	mux.Handle("/v1/embed/reports/{name}/map", perReader(NewEmbedMaps(embed)))
	// The rows behind a mark an embedded reader clicked: a render of one bar.
	mux.Handle("/v1/embed/reports/{name}/rows", perReader(NewEmbedRows(embed)))
	// The element itself, for a host page to load. Code rather than a read of
	// anything, so no token — see Script.
	if len(d.Script) > 0 {
		mux.Handle("/v1/embed/cronos-embed.js", NewScript(d.Script))
		// A page holding the element, for a native app's WebView. Mounted
		// with the script because it is nothing without it.
		mux.Handle("/v1/embed/frame", NewFrame())
	}
	// The deployment's own map tiles. No token, like the script — a tile is
	// a picture of streets — and limited by address: a map opening asks for
	// a few dozen at once, and panning a few dozen more.
	if d.Tiles != nil {
		mux.Handle("/v1/tiles/{style}/{z}/{x}/{file}", limited(NewTileProxy(d.Tiles, d.Log),
			NewLimit(tileRate, tileBurst), "Too many map tiles. Try again shortly."))
	}
	// The portal's own read. A separate path from the embed one because the
	// two have different callers and different audiences, and the audience
	// check should be the first thing a handler does rather than a branch
	// inside it.
	// Grants, where there is a store to have recorded any. A report nobody
	// granted opens for the whole project, so a deployment that sets none sees
	// no change at all.
	granting, _ := d.Roster.(Granting)
	portalReports := NewPortalReports(embed, author, d.Log).WithGrants(granting)
	mux.Handle("/v1/reports/{name}", perReader(portalReports))
	mux.Handle("/v1/reports/{name}/map", perReader(NewPortalMaps(portalReports)))
	mux.Handle("/v1/reports/{name}/rows", perReader(NewPortalRows(portalReports)))
	if d.Explains != nil {
		mux.Handle("/v1/reports/{name}/explain",
			NewLimited(NewExplain(portalReports, d.Explains, d.Log),
				NewLimit(explainRate, explainBurst), "Too many questions. Try again in a minute.").
				BehindProxy(d.BehindProxy).By(ByBearer))
	}

	// Sending renders a document and hands it to a delivery channel, so it is
	// limited like a render rather than not at all: the cost is a typesetter
	// and somebody else's mail relay.
	if d.Sends != nil {
		// Gated like the read it renders. Sending is how a restricted report
		// leaves as a PDF to an address somebody typed, and it consulted no
		// grant at all — an editor refused the report could still mail it.
		mux.Handle("/v1/reports/{name}/send",
			perReader(NewSend(d.Sends, author, d.Log).WithGrants(granting)))
	}

	// What the project contains, in one request. A browsing interface asking
	// for the names and then once per name is a page that loads in a hundred
	// round trips.
	mux.Handle("/v1/catalog",
		NewCatalog(d.Projects, author, d.Log).WithChannels(d.Channels).WithGrants(granting).
			Explaining(d.Explains != nil))

	/*
	   Managing who sees what, where there is somewhere to record it.

	   Not mounted on a file-backed deployment: there is no table to hold a
	   grant, so every one of these routes could only ever say so — and an
	   endpoint that exists to say no is one somebody spends an afternoon
	   probing.
	*/
	if admin, ok := d.Roster.(Administering); ok {
		groups := NewGroups(admin, author, d.Log)
		mux.Handle("/v1/groups", groups)
		mux.Handle("/v1/groups/{id}", groups)
		mux.Handle("/v1/groups/{id}/members", groups)
		mux.Handle("/v1/reports/{name}/grants", NewReportGrants(admin, author, d.Log))
	}

	// Sharing needs somewhere to record what was handed out, so that it can be
	// withdrawn. A deployment without one has no way to take a link back, and
	// a link that cannot be taken back is not a link anybody should be offered.
	if d.Shares != nil {
		/*
		   And sharing, which is the same report reached by a different door.

		   A share is a durable link that opens without an account — the one
		   unauthenticated route in this API — so creating one for a report the
		   caller may not open converts a refusal into anonymous access.
		*/
		h := NewShares(d.Shares, author, d.Log).WithGrants(granting)
		mux.Handle("/v1/shares", h)
		mux.Handle("/v1/shares/{id}", h)
		// Opening is the only route here with no credential but the id itself,
		// so it is the only one whose rate decides whether the id space can be
		// walked. The other two are behind a token already.
		mux.Handle("/v1/shares/{id}/open",
			limited(h, NewLimit(shareRate, shareBurst),
				"Too many attempts. Try again shortly."))
	}

	// Liveness and readiness are different questions, and answering only the
	// first is how a load balancer keeps sending work to a process whose
	// warehouse has gone away.
	//
	// Liveness: this process is running, do not restart it. Unconditional on
	// purpose — a liveness probe that fails because a database is unreachable
	// restarts a healthy process and does not fix the database.
	mux.HandleFunc("/v1/health", func(w http.ResponseWriter, _ *http.Request) {
		send(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	// Readiness: send it work. This one asks.
	mux.Handle("/v1/ready", NewReady(d.Log, d.Ready...))
	// Which build this is, for the portal's About page. Behind a session,
	// unlike the two above: see About.
	mux.Handle("/v1/about", NewAbout(author))

	if d.Metrics != nil && !d.MetricsElsewhere {
		mux.Handle("/v1/metrics", d.Metrics)
	}

	/*
	   What a sign-in page needs to know before anybody has signed in.

	   Unauthenticated, and it has to be: the page asking is the one nobody has
	   a session for yet. It says which methods exist and nothing else — not
	   the issuer, not the client id, not whether a given address has an
	   account — because a page that renders a button is all this is for.
	*/
	/*
	   Whether a forgotten password can be recovered is part of the same answer.

	   A "forgot your password?" link that leads to "this deployment cannot send
	   email" is worse than no link: it is a promise made to somebody who is
	   already locked out. The sign-in page asks first and says who to contact
	   instead. Still nothing about any particular address — only what this
	   deployment can do at all.
	*/
	canReset := false
	if resets, ok := d.Roster.(Resets); ok && d.Roster != nil {
		canReset = NewReset(resets, d.Post, d.Portal, d.Log).Available()
	}

	mux.HandleFunc("/v1/auth/methods", func(w http.ResponseWriter, _ *http.Request) {
		methods := map[string]any{"password": d.Users != nil, "reset": canReset}
		if flow := extension.SignIn(); flow != nil {
			methods["sso"] = map[string]string{"provider": flow.Name()}
		}
		send(w, http.StatusOK, methods)
	})

	// Sign-in exists only where there is somewhere to check credentials.
	// Mounted against nothing it would refuse every attempt identically, which
	// is indistinguishable from a wrong password and impossible to debug.
	if d.Users != nil {
		mux.Handle("/v1/auth/login",
			limited(NewAuth(d.Users, d.Signer, d.Log).
				WithFactors(d.Factors).WithPolicies(d.Policies),
				NewLimit(signInRate, signInBurst),
				"Too many sign-in attempts. Try again in a minute."))
	}

	/*
	   Sign-in through somebody else's directory, where a provider registered
	   one. Mounted from the seam rather than from configuration: the whole
	   point of internal/extension is that a build decides what it can do, and
	   a route that exists to say "no provider" is one somebody spends an
	   afternoon probing.
	*/
	if flow := extension.SignIn(); flow != nil {
		sso := NewSSO(flow, d.Signer, d.Directory, author, d.Log).
			In(d.Org, d.Project, "viewer").BehindProxy(d.BehindProxy)
		// Limited like sign-in: it reaches an identity provider, which is
		// somebody else's service and somebody else's rate limit.
		mux.Handle("/v1/auth/sso/start",
			limited(sso, NewLimit(signInRate, signInBurst), "Too many attempts. Try again in a minute."))
		mux.Handle("/v1/auth/sso/callback", sso)
		mux.Handle("/v1/auth/sso/logout", sso)
	}

	// Who has access, and the ways it changes. Only where there is somewhere
	// to keep people: a file-backed deployment has no accounts to manage.
	if d.Roster != nil {
		invite := NewInvite(d.Invitations, d.Post, d.Portal, d.Log)

		people := NewPeople(d.Roster, author, d.Log).Inviting(invite).Admitting(d.Memberships)
		mux.Handle("/v1/people", people)
		mux.Handle("/v1/people/{id}", people)
		mux.Handle("/v1/people/invitations", people)
		mux.Handle("/v1/people/invitations/{id}", people)

		// The one route in this API that takes no session, because the person
		// using it has no account yet. Limited per address: the secret is
		// unguessable, so this is not what stops an attack on it — it stops an
		// unauthenticated endpoint that runs bcrypt from being a way to spend
		// somebody else's CPU.
		if invite.Available() {
			mux.Handle("/v1/auth/invitation",
				limited(NewAcceptance(d.Invitations, d.Signer, d.Log),
					NewLimit(AcceptRate, AcceptBurst),
					"Too many attempts. Wait a minute."))
		}

		/*
		   Getting back in without being able to sign in.

		   Mounted whenever there is a roster and a way to send mail, which is
		   the same condition an invitation needs and for the same reason: both
		   are a secret that has to reach a person rather than the browser that
		   asked for it.

		   Both routes take no session — the caller has no way to have one, which
		   is the whole situation. Limited per address like every other
		   unauthenticated auth route: asking is cheap and floods a mailbox,
		   spending runs bcrypt.
		*/
		if resets, ok := d.Roster.(Resets); ok {
			reset := NewReset(resets, d.Post, d.Portal, d.Log)
			if reset.Available() {
				for _, path := range []string{
					"/v1/auth/password/forgot", "/v1/auth/password/reset",
				} {
					mux.Handle(path, limited(reset, NewLimit(AcceptRate, AcceptBurst),
						"Too many attempts. Wait a minute."))
				}
			}
		}

		// Ending every session this account holds. Unlimited on purpose: it is
		// idempotent, it takes nothing to guess at, and it is pressed by
		// somebody whose laptop has just been taken.
		mux.Handle("/v1/auth/profile", NewProfile(d.Roster, author, d.Log))

		/*
		   Administering the deployment rather than a project.

		   Mounted beside the rest, and the only thing keeping one customer's
		   administrator out of another's accounts is the check at the top of
		   this handler — every other route in this API is scoped by the
		   caller's own organisation and project, and these deliberately are
		   not. Somebody without the permission is answered 404 rather than 403,
		   so probing does not confirm the tier exists.
		*/
		/*
		   The first run.

		   Mounted outside the sign-in requirement because on a fresh install
		   there is nobody to sign in as, and rate limited per address because
		   it is unauthenticated: not to protect the deployment — the endpoint
		   closes itself the moment an account exists — but so that a machine
		   asking a thousand times a second cannot make the answer expensive.
		*/
		setup := NewSetup(d.Accounts, d.Signer, d.Log)
		// A single-project deployment can be told what it is called; one
		// configured to serve several already was.
		if one, ok := d.Projects.(*One); ok {
			setup = setup.Serving(one)
		}
		if setup.Available() {
			mux.Handle("/v1/setup", limited(setup, NewLimit(signInRate, signInBurst),
				"Too many attempts. Try again in a minute."))
		}

		if d.Platform != nil {
			platform := NewPlatformAPI(d.Platform, author, d.Log)
			for _, path := range []string{
				"/v1/platform/tenants", "/v1/platform/people", "/v1/platform/people/{id}",
				"/v1/platform/admins", "/v1/platform/admins/{id}",
				"/v1/platform/org-roles/{id}",
			} {
				mux.Handle(path, platform)
			}
		}
		if d.Updates != nil {
			accounts, _ := d.Users.(Confirmer)
			updates := NewUpdatesAPI(d.Updates, author, accounts, d.Log)
			for _, path := range []string{
				"/v1/platform/updates", "/v1/platform/updates/check",
				"/v1/platform/updates/policy",
			} {
				mux.Handle(path, updates)
			}
			// Throttled like a sign-in: it takes a password.
			mux.Handle("/v1/platform/updates/apply", limited(updates,
				NewLimit(signInRate, signInBurst), "Too many attempts. Try again in a minute."))
		}
		if d.Fleet != nil {
			workers := NewWorkersAPI(d.Fleet, author, d.Log)
			for _, path := range []string{
				"/v1/platform/workers", "/v1/platform/workers/{id}",
				"/v1/platform/workers/{id}/enrollment",
			} {
				mux.Handle(path, workers)
			}
			link := NewWorkerLink(d.Fleet, d.Log)
			if d.Snapshots != nil {
				link = link.WithSnapshots(d.Snapshots)
				mux.Handle("/v1/worker/snapshot", link)
			}
			if d.Jobs != nil {
				link = link.WithJobs(d.Jobs)
				mux.Handle("/v1/worker/jobs", link)
				mux.Handle("/v1/worker/jobs/{id}", link)
			}
			mux.Handle("/v1/worker/enroll", limited(link, NewLimit(signInRate, signInBurst),
				"Too many attempts. Try again in a minute."))
			mux.Handle("/v1/worker/hello", link)
			if rel, ok := d.Updates.(WorkerReleases); ok {
				link.WithReleases(rel)
				mux.Handle("/v1/worker/release/{name}", link)
			}
		}
		mux.Handle("/v1/auth/sessions/end", NewSessions(d.Roster, author, d.Signer, d.Log))

		/*
		   Entering another project in the same organization.

		   Beside the session routes because that is what it does: it mints a
		   new session naming a different project, having checked a grant that
		   allows it — a membership in that project, or an organization role
		   over all of them.

		   Registered wherever there is a records store to read those from. It
		   used to be registered only where an org role might exist, on the
		   reasoning that nothing else could use it; memberships are the
		   something else, and every account has one.
		*/
		if d.OrgProjects != nil {
			mux.Handle("/v1/auth/project",
				NewEnterProject(d.OrgProjects, author, d.Signer, d.Log))
		}
		if d.Affiliations != nil {
			mux.Handle("/v1/auth/orgs", NewOrganizations(d.Affiliations, author, d.Log))
		}
		if d.OrgRoster != nil {
			mux.Handle("/v1/org/people", NewOrgPeople(d.OrgRoster, author, d.Log))
		}

		/*
		   Second factors, all four routes about the caller's own account.

		   There is deliberately no path by which an administrator enrols,
		   inspects or removes somebody else's: enrolling for another person is
		   meaningless — they hold the phone — and removing one is precisely
		   what a social-engineering call asks for.
		*/
		if d.Policies != nil {
			mux.Handle("/v1/policy", NewPolicyAPI(d.Policies, author, d.Log))
		}

		if d.Factors != nil {
			factor := NewFactor(d.Factors, d.Roster, author, d.Org, d.Log).
				Upgrading(d.Signer)
			// Confirming, removing and replacing codes all take a code, so all
			// of them are limited like sign-in: an unbounded rate here is an
			// unbounded number of guesses at six digits from inside a borrowed
			// session.
			//
			// Removal is DELETE on the bare path, and it used to be mounted
			// outside this loop while the comment above it said otherwise —
			// the one route taking a guessable code with nothing bounding the
			// guesses.
			for _, path := range []string{
				"/v1/auth/factor",
				"/v1/auth/factor/start", "/v1/auth/factor/confirm", "/v1/auth/factor/codes",
			} {
				mux.Handle(path, limited(factor, NewLimit(signInRate, signInBurst),
					"Too many attempts. Try again in a minute."))
			}
		}

		// Limited like sign-in rather than like a render: it takes the current
		// password, so an unbounded rate is an unbounded number of guesses at
		// it from inside a borrowed session.
		mux.Handle("/v1/auth/password",
			limited(NewPassword(d.Roster, author, d.Log), NewLimit(signInRate, signInBurst),
				"Too many attempts. Try again in a minute."))
	}

	// Management is open to an author with a portal token or to a pipeline
	// with the shared key. Mounted when either can exist.
	if d.Publish != nil && (author.Enabled() || (d.Admin != nil && d.Admin.Enabled())) {
		// A read falls back to what the process booted with, for the
		// definitions no store has a copy of — a directory-bootstrapped
		// deployment answering for a report that plainly renders. Resolved per
		// request now, so the fallback is this caller's project and not
		// whichever one the process was configured with.
		// Grants here too. Without them this path served the full YAML of a
		// report the catalogue had just hidden and /v1/reports had just
		// refused, which made the whole control advisory.
		handler := NewDefinitions(d.Publish, d.Store, author, d.Log).
			WithProjects(d.Projects).WithGrants(granting)
		mux.Handle("/v1/definitions", handler)
		mux.Handle("/v1/definitions/{kind}/{name}", handler)
		mux.Handle("/v1/definitions/{kind}/{name}/versions", handler.History())
		mux.Handle("/v1/definitions/{kind}/{name}/versions/{version}", handler.History())
		mountPreview(mux, d, author, perReader)

		// Both resolve their project per request. A deployment with no named
		// sources, or no scheduler armed, answers from the project rather than
		// from a nil check here — see Project.
		mux.Handle("/v1/datasources/{name}/test", NewDataSources(d.Projects, author, d.Log))
		// Moving reports to another source: an administrator's, a step at a
		// time — see package move.
		mux.Handle("/v1/moves/{step}", NewMoves(d.Projects, author, d.Log))
		// Running a schedule renders and delivers a report on demand, so it is
		// the same question as sending one.
		mux.Handle("/v1/schedules/{name}/run",
			NewSchedules(d.Projects, author, d.Log).WithGrants(granting))

		// Secrets, for an author or a pipeline, never an embed token. Mounted
		// even where no key seals them, so the portal can say what to set
		// rather than failing to reach an endpoint.
		if d.Secrets != nil {
			secrets := NewSecretsAPI(d.Secrets, author, d.Log)
			mux.Handle("/v1/secrets", secrets)
			mux.Handle("/v1/secrets/{name}", secrets)
		}

		// What an organization's queries cost. Never behind an embed token:
		// it names every report and the shape of every statement behind them.
		if d.Workload != nil {
			mux.Handle("/v1/org/performance/queries", NewPerformance(d.Workload, author, d.Log))
		}
		if d.Plans != nil {
			mux.Handle("/v1/org/performance/plans/{fingerprint}", NewPerformancePlans(d.Plans, author, d.Log))
		}
		if d.Advice != nil {
			mux.Handle("/v1/org/performance/recommendations", NewPerformanceAdvice(d.Advice, author, d.Log))
		}
		if d.Recommends != nil && d.Advises != nil {
			mux.Handle("/v1/org/performance/recommendations/{id}/explain",
				NewLimited(NewPerformanceExplain(d.Recommends, d.Advises, author, d.Log),
					NewLimit(explainRate, explainBurst), "Too many questions. Try again in a minute.").
					BehindProxy(d.BehindProxy).By(ByBearer))
		}
		if d.Speeds != nil {
			mux.Handle("/v1/org/performance/reports/{name}/speed", NewPerformanceSpeed(d.Speeds, author, d.Log))
		}
		if d.Fixes != nil {
			fixes := NewPerformanceFixes(d.Fixes, author, d.Log)
			mux.Handle("/v1/org/performance/recommendations/{id}/apply", fixes)
			mux.Handle("/v1/org/performance/applied", fixes)
		}

		// Behind the admin key and never the embed token: a run record names
		// every recipient of a burst.
		if d.Runs != nil {
			h := NewRuns(d.Runs, author, d.Log).WithProjects(d.Projects)
			mux.Handle("/v1/runs", h)
			mux.Handle("/v1/runs/{id}", h)
			// The recovery for a burst that stopped halfway: re-send the
			// period to whoever did not get it, and to nobody else.
			mux.Handle("/v1/runs/{id}/resume", h)
		}
	}

	/*
	   A session that may only enrol reaches the enrolment routes and nothing
	   else.

	   Around the whole mux rather than inside each handler, and an allow-list
	   rather than a deny-list: a route added tomorrow is refused to these
	   sessions until somebody deliberately lists it. See OnlyEnrolment.
	*/
	var handler http.Handler = mux
	if d.Policies != nil {
		handler = OnlyEnrolment(mux, author)
	}
	if d.ViewOnly {
		handler = ViewOnly(handler)
	}

	// Outermost, so a panic in the CORS layer is caught too and every request
	// gets an id — including the ones refused before they reach a handler.
	observed := NewObserved(NewCORS(d.Origins, Origin(handler)), d.Log)
	if d.Metrics != nil {
		observed = observed.WithMetrics(d.Metrics)
	}
	return observed
}
