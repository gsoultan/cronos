// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// PreviewDocument typesets a draft: the PDF its paginated output would be,
// before anybody has published it.

package api

import (
	"net/http"

	"github.com/gsoultan/cronos/internal/core/definition"
	"github.com/gsoultan/cronos/internal/core/principal"
)

/*
PreviewDocument typesets a draft: the PDF its paginated output would be, before
anybody has published it.

Everything Preview holds to holds here, because it is the same act on paper:
publishing's bar to ask, the project resolved before the draft is looked at,
the draft checked as a publish checks it, and the rows read as the caller —
the runner applies their row scope, so a draft prints only what the published
report would print for them. Nothing is kept, and the document is sent with
no-store: it is one person's rows.

The parameters go through; the filters do not, because a delivered document is
not filtered by its reader and a preview that was would be a different PDF.
*/
type PreviewDocument struct {
	*Preview
}

// ServeHTTP handles POST /v1/preview/document.
func (p PreviewDocument) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if pr, req, ok := p.read(w, r); ok {
		p.print(w, r, pr, req)
	}
}

// print checks the draft and typesets its paginated output in the caller's
// project — the project first, for the reason draw gives.
func (p PreviewDocument) print(w http.ResponseWriter, r *http.Request, pr principal.Principal, req previewRequest) {
	project, err := p.projects.Project(r.Context(), pr)
	if err != nil {
		fail(w, http.StatusForbidden, "You may not draft reports in this project.")
		return
	}
	if project.Documents == nil {
		fail(w, http.StatusNotImplemented, "This server does not typeset PDFs.")
		return
	}
	report, err := p.drafts.Draft(r.Context(), []byte(req.Report), pr)
	if err != nil {
		p.refuse(w, err)
		return
	}
	output := req.Output
	if output == "" {
		paper, ok := report.Rendered(definition.Paginated)
		if !ok {
			fail(w, http.StatusUnprocessableEntity, "This draft has no PDF output to preview.")
			return
		}
		output = paper.Name
	}
	doc, err := project.Documents.Statement(r.Context(), report, output, req.Params, pr)
	if err != nil {
		audit(r.Context(), p.log, pr, ActionPreview, report.Name, Refused, scopeOf(pr))
		p.refuse(w, err)
		return
	}
	audit(r.Context(), p.log, pr, ActionPreview, report.Name, Allowed, scopeOf(pr))
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", `inline; filename="preview.pdf"`)
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(doc.Document)
}
