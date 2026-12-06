// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Definitions serves the management API for reading and publishing definitions.

package api

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	codec "github.com/gsoultan/cronos/internal/adapter/codec/yaml"
	"github.com/gsoultan/cronos/internal/app/publish"
	"github.com/gsoultan/cronos/internal/core/definition"
	"github.com/gsoultan/cronos/internal/core/principal"
	"github.com/gsoultan/cronos/internal/core/query"
)

// maxDefinition caps a submitted document. A dataset is a few kilobytes of
// YAML; a megabyte of it is a mistake or an attempt to make the server hold it.
const maxDefinition = 256 << 10

// Definitions serves the management API.
// Principals is whatever decides who a management request acts as: the shared
// key a pipeline holds, or a portal token an author signed in with.
type Principals interface {
	Principal(r *http.Request) (principal.Principal, bool)
}

// Loaded is whatever the server is actually running, for the definitions no
// store has a copy of.
type Loaded interface {
	Raw(kind, name string) ([]byte, bool)
}

/*
Publishing is validating and storing a definition, and removing one.

An interface rather than the service, because one process may serve several
projects and each has its own — its own datasets to check a report against, and
its own engines to prove a block will run. A single *publish.Service satisfies
it directly, which is what a one-project deployment passes.
*/
type Publishing interface {
	Publish(ctx context.Context, raw []byte, pr principal.Principal) (publish.Result, error)
	// PublishIf stores only if the definition is still at the version the
	// caller read, so two editors do not silently overwrite each other.
	PublishIf(ctx context.Context, raw []byte, pr principal.Principal,
		expect string) (publish.Result, error)
	Delete(ctx context.Context, pr principal.Principal, kind, name string) error
}

type Definitions struct {
	svc   Publishing
	store publish.Store
	auth  Principals
	log   *slog.Logger
	/*
	   gate hides the definitions of reports the caller may not open.

	   This path had no authorization beyond tenancy, which made the whole
	   grant feature advisory: /v1/catalog hid a restricted report and
	   /v1/reports/{name} answered 404, while GET /v1/definitions listed its
	   name and GET /v1/definitions/report/{name} returned the entire YAML —
	   and through its dataset, the SQL, the table and column names and the
	   row-level predicates.
	*/
	gate gate
	// projects resolves the caller's own running view, for the read that falls
	// back to it. A directory is not multi-tenant, so serving one to any
	// principal that asked would be a cross-project read through the one path
	// that does not go via a store — which is where such a hole would live.
	projects Projects
}

// NewDefinitions wires the handler.
func NewDefinitions(s Publishing, st publish.Store, a Principals, log *slog.Logger) *Definitions {
	return &Definitions{svc: s, store: st, auth: a, log: log}
}

/*
WithProjects lets a read fall back to what the server booted with.

A deployment whose definitions came from a directory and whose store is a
database has both: the store holds what anybody published, and the directory
holds everything else. Without the fallback, a report that plainly renders
answers 404 when asked what it says, which is a contradiction an author cannot
act on.

Resolved per request rather than held, so the fallback is this caller's project
— the version that held one org and project served whichever the process was
configured with, which was correct only because a process served one.
*/
func (d *Definitions) WithProjects(p Projects) *Definitions {
	d.projects = p
	return d
}

// ServeHTTP handles /v1/definitions and /v1/definitions/{kind}/{name}.
func (d *Definitions) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	pr, ok := d.auth.Principal(r)
	if !ok {
		// The same sentence for a missing key and a wrong one.
		fail(w, http.StatusUnauthorized, "Not authorised.")
		return
	}

	kind, name := r.PathValue("kind"), r.PathValue("name")
	switch {
	case r.Method == http.MethodPost && kind == "":
		d.publish(w, r, pr)
	case r.Method == http.MethodGet && kind == "":
		d.list(w, r, pr)
	case r.Method == http.MethodGet:
		d.get(w, r, pr, kind, name)
	case r.Method == http.MethodDelete:
		d.delete(w, r, pr, kind, name)
	default:
		fail(w, http.StatusMethodNotAllowed, "Not a method this endpoint takes.")
	}
}

func (d *Definitions) publish(w http.ResponseWriter, r *http.Request, pr principal.Principal) {
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxDefinition))
	if err != nil {
		fail(w, http.StatusRequestEntityTooLarge, "That document is too large.")
		return
	}

	/*
	   If-Match, where the caller offered one.

	   Absent means unconditional, which is what a deployment pipeline wants: it
	   publishes from a git repository that *is* the source of truth, and being
	   refused because the running copy differs would refuse the deploy for
	   doing its job. An editor is the other case — it read a specific version
	   and is proposing a change to that one.

	   Only the first, because a definition has one version and a list of
	   alternatives has no meaning here. `*` is the HTTP spelling of "as long as
	   it exists", which is not a question this endpoint needs asked.
	*/
	expect := strings.Trim(strings.TrimSpace(r.Header.Get("If-Match")), `"`)
	if expect == "*" {
		expect = ""
	}

	result, err := d.svc.PublishIf(r.Context(), raw, pr, expect)
	if err != nil {
		d.refuse(w, err)
		return
	}
	d.log.Info("published", "kind", result.Kind, "name", result.Name, "version", result.Version)
	audit(r.Context(), d.log, pr, ActionPublish, result.Kind+"/"+result.Name, Allowed,
		map[string]any{"version": result.Version})
	send(w, http.StatusOK, result)
}

// WithGrants hides the definitions of reports the caller has not been granted.
// Absent, every definition in the project is readable by anybody in it, which
// is the behaviour before grants existed.
func (d *Definitions) WithGrants(g Granting) *Definitions {
	d.gate = gate{grants: g, log: d.log}
	return d
}

func (d *Definitions) list(w http.ResponseWriter, r *http.Request, pr principal.Principal) {
	entries, err := d.store.List(r.Context(), pr)
	if err != nil {
		d.log.Error("listing definitions failed", "err", err)
		fail(w, http.StatusInternalServerError, "Could not read the definitions.")
		return
	}
	if entries, err = d.readable(r.Context(), pr, entries); err != nil {
		fail(w, http.StatusServiceUnavailable, "Could not check which reports you may open.")
		return
	}
	if entries == nil {
		// An empty array, never null: a client iterating the response should
		// not have to know which one an empty repository produces.
		entries = []publish.Entry{}
	}
	send(w, http.StatusOK, map[string]any{"definitions": entries})
}

// get returns the document exactly as it was submitted.
//
// The bytes, not a re-serialisation: comments and ordering are the author's,
// and a management API that hands back its own rendering makes every round
// trip a diff.
func (d *Definitions) get(w http.ResponseWriter, r *http.Request, pr principal.Principal, kind, name string) {
	if d.withheld(w, r, pr, kind, name) {
		return
	}
	raw, err := d.store.Get(r.Context(), pr, canonicalKind(kind), name)
	if err != nil {
		// The store first, so a published edit wins over the file it was read
		// from — the fallback answers for what nobody has changed yet.
		fallback, ok := d.fromLoaded(r.Context(), pr, canonicalKind(kind), name)
		if !ok {
			fail(w, http.StatusNotFound, "No such definition.")
			return
		}
		raw = fallback
	}
	w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	/*
	   The version, so an editor can say what it started from.

	   A content address rather than a counter, which is what makes it work
	   across the two stores and across a restore: the same bytes are the same
	   version wherever they are. An editor sends it back as If-Match and a save
	   built on somebody else's replaced copy is refused rather than silently
	   discarding theirs.
	*/
	w.Header().Set("ETag", strconv.Quote(publish.Version(raw)))
	_, _ = w.Write(raw)
}

// withheld refuses a definition the caller may not read, and says whether it
// did. 404 rather than 403 either way, the answer a definition that does not
// exist gets.
func (d *Definitions) withheld(w http.ResponseWriter, r *http.Request, pr principal.Principal,
	kind, name string) bool {

	switch canonicalKind(kind) {
	case codec.KindReport:
		// A report the caller may not open is one they may not read either:
		// telling somebody a definition is there and that they are not on its
		// list is the fact the grant was made to withhold.
		allowed, known := d.gate.may(r.Context(), pr, name)
		if !known {
			fail(w, http.StatusServiceUnavailable, "Could not check who may open this report.")
			return true
		}
		if !allowed {
			audit(r.Context(), d.log, pr, ActionRead, name, Refused,
				map[string]any{"reason": "not granted", "via": "definitions"})
			fail(w, http.StatusNotFound, "No such definition.")
			return true
		}
	case codec.KindDataSource:
		// A datasource's document is for the people who may change it. It can
		// hold a password written inline — allowed, and what a first
		// deployment does — and it names the host and the account every report
		// reads with. Nothing a viewer does needs either, and this served both.
		if !pr.CanEdit() {
			fail(w, http.StatusNotFound, "No such definition.")
			return true
		}
	}
	return false
}

// fromLoaded answers from the running view, which is scoped to the one
// project this process serves — so a principal from another may not read it.
func (d *Definitions) fromLoaded(ctx context.Context, pr principal.Principal,
	kind, name string) ([]byte, bool) {

	if d.projects == nil {
		return nil, false
	}
	project, err := d.projects.Project(ctx, pr)
	if err != nil {
		return nil, false
	}
	loaded, ok := project.Definitions.(Loaded)
	if !ok {
		return nil, false
	}
	return loaded.Raw(kind, name)
}

// delete removes a definition, through the service rather than the store.
//
// The store checks the tenant and nothing else. Going straight to it meant a
// viewer's token could remove whatever it named, and that whatever it removed
// might be the dataset a report reads.
func (d *Definitions) delete(w http.ResponseWriter, r *http.Request, pr principal.Principal, kind, name string) {
	if err := d.svc.Delete(r.Context(), pr, canonicalKind(kind), name); err != nil {
		audit(r.Context(), d.log, pr, ActionDelete, canonicalKind(kind)+"/"+name, Refused,
			map[string]any{"reason": err.Error()})
		d.refuse(w, err)
		return
	}
	d.log.Info("deleted", "kind", kind, "name", name, "by", pr.Subject)
	audit(r.Context(), d.log, pr, ActionDelete, canonicalKind(kind)+"/"+name, Allowed, nil)
	w.WriteHeader(http.StatusNoContent)
}

// refuse maps a publish failure to a status.
//
// Validation messages are returned in full, and that is the point of the
// endpoint: an author publishing from a pipeline gets the sentence that says
// which field is wrong, not a status code and a shrug.
func (d *Definitions) refuse(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, publish.ErrForbidden):
		fail(w, http.StatusForbidden, "Not permitted to change definitions.")
	case errors.Is(err, publish.ErrUnsupported):
		fail(w, http.StatusBadRequest, err.Error())
	// Conflict, not a bad request: nothing about what was asked is malformed,
	// and the sentence names what would break so somebody can go and fix it.
	case errors.Is(err, publish.ErrInUse):
		fail(w, http.StatusConflict, err.Error())
	// Also a conflict, and the one an editor will actually meet: somebody else
	// saved this while they were working on it. The sentence carries both
	// versions, because "try again" without saying what changed is how people
	// re-apply an edit on top of the thing that just replaced it.
	case errors.Is(err, publish.ErrStale):
		fail(w, http.StatusConflict, err.Error())
	case errors.Is(err, publish.ErrNotFound):
		fail(w, http.StatusNotFound, err.Error())
	case
		errors.Is(err, codec.ErrDecode),
		errors.Is(err, definition.ErrInvalid),
		errors.Is(err, query.ErrBadTemplate):
		fail(w, http.StatusUnprocessableEntity, err.Error())
	default:
		d.log.Error("publish failed", "err", err)
		fail(w, http.StatusInternalServerError, "Could not store the definition.")
	}
}

// canonicalKind maps the plural in a URL to the kind in a document.
//
// URLs are lowercase and plural because that is what a REST client expects;
// documents say Dataset because that is what the format says. Mapping between
// them here keeps both idiomatic instead of making one of them ugly.
func canonicalKind(urlKind string) string {
	switch strings.ToLower(urlKind) {
	case "datasets", "dataset":
		return codec.KindDataset
	case "reports", "report":
		return codec.KindReport
	// Every spelling of the one kind a viewer may not read, so the check above
	// cannot be stepped around by asking in lowercase.
	case "datasources", "datasource":
		return codec.KindDataSource
	case "templates", "template":
		return codec.KindTemplate
	}
	return urlKind
}

/*
readable narrows a listing to the definitions the caller may see.

Only reports are grant-controlled, so only reports are filtered — a dataset or
a datasource is not something a grant names, and hiding one would break an
editor who may legitimately author over it.

That is a deliberate limit worth stating: a restricted report's *dataset*
remains readable, and with it the query behind the numbers. Grants restrict a
report, not the warehouse.
*/
func (d *Definitions) readable(ctx context.Context, pr principal.Principal,
	entries []publish.Entry) ([]publish.Entry, error) {

	if d.gate.grants == nil {
		return entries, nil
	}

	reports := make([]string, 0, len(entries))
	for _, e := range entries {
		if e.Kind == "Report" {
			reports = append(reports, e.Name)
		}
	}
	if len(reports) == 0 {
		return entries, nil
	}

	open, known := d.gate.visible(ctx, pr, reports)
	if !known {
		return nil, errUnknownAccess
	}

	out := make([]publish.Entry, 0, len(entries))
	for _, e := range entries {
		if e.Kind == "Report" && !open[e.Name] {
			continue
		}
		out = append(out, e)
	}
	return out, nil
}

// errUnknownAccess means the grants could not be read, so no listing can be
// trusted. Refusing beats serving one that might be complete.
var errUnknownAccess = errors.New("api: could not read report grants")
