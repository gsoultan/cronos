// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Frame serves the page a native app's WebView opens a report in.

package api

import (
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"strings"
)

/*
Frame serves /v1/embed/frame: a page holding one `<cronos-report>`, for an app
with no web page of its own to put the element on — a Flutter, iOS or Android
app showing a report in a WebView.

It is not the iframe path AGENTS.md rules out. That rule is about a browser
page framing ours, and this page refuses to be framed at all (frame-ancestors
'none', X-Frame-Options DENY). In a WebView it is the top-level document, and
the app that owns the WebView owns everything a frame would have had to guard:
there is no other page to click-jack it from, no navigation to escape to, no
third-party storage, no postMessage.

The page holds no data and no credential, so it is unauthenticated, like the
script. The app gives it a token through the WebView's JavaScript bridge, never
in the URL, where it would land in server logs and the WebView's history:

	cronosFrame.open({report, token, filters, controls})
	cronosFrame.setToken(token) · setFilters(filters) · reload()

and hears back through a JavaScript channel named CronosHost, which only an
app's WebView defines, as JSON: ready, load, error, filter and height.

Served from the cronos origin, the element's requests are same-origin, so an
app needs no CORS entry — it has no origin to give one.
*/
type Frame struct {
	page []byte
	csp  string
}

// frameScript is the bridge between the app and the element. Kept small and
// inline so the page is one request; the CSP allows exactly these bytes by
// their hash.
const frameScript = `
const post = (m) => { try { window.CronosHost && window.CronosHost.postMessage(JSON.stringify(m)) } catch (_) {} }
let report = null
function make() {
  if (report) return report
  report = document.createElement('cronos-report')
  report.setAttribute('endpoint', location.origin)
  report.addEventListener('cronos:load', (e) => post({ type: 'load', report: e.detail.report }))
  report.addEventListener('cronos:error', (e) => post({ type: 'error', message: e.detail.message }))
  report.addEventListener('cronos:filter', (e) => post({ type: 'filter', name: e.detail.name, value: e.detail.value ?? null, filters: e.detail.filters }))
  new ResizeObserver(() => post({ type: 'height', height: Math.ceil(document.documentElement.scrollHeight) })).observe(document.body)
  return report
}
window.cronosFrame = Object.freeze({
  open(o) {
    const r = make()
    // Detached while it is set up, so a second open loads once, not per attribute.
    r.remove()
    if (o.controls) r.setAttribute('controls', String(o.controls))
    r.filters = o.filters || {}
    r.setAttribute('report', String(o.report))
    r.setAttribute('token', String(o.token))
    document.body.append(r)
  },
  setToken(t) { make().setAttribute('token', String(t)) },
  setFilters(f) { make().filters = f || {} },
  reload() { if (report) report.load() },
})
post({ type: 'ready' })
`

const framePage = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="referrer" content="no-referrer">
<title>Report</title>
<style>html,body{margin:0;background:transparent}body{padding:12px}cronos-report{display:block}</style>
<script type="module" src="/v1/embed/cronos-embed.js"></script>
<script type="module">` + frameScript + `</script>
</head>
<body></body>
</html>
`

// NewFrame builds the page and the policy that allows exactly its script.
func NewFrame() *Frame {
	sum := sha256.Sum256([]byte(frameScript))
	hash := "'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"
	csp := strings.Join([]string{
		"default-src 'none'",
		"script-src 'self' " + hash,
		// The charts set style attributes as they draw.
		"style-src 'self' 'unsafe-inline'",
		// Map tiles and the providers' logos come from their own hosts.
		"img-src 'self' https: data: blob:",
		// The report's API, and the credit line a tile provider serves.
		"connect-src 'self' https:",
		"font-src 'self' data:",
		"base-uri 'none'",
		"form-action 'none'",
		"frame-ancestors 'none'",
	}, "; ")
	return &Frame{page: []byte(framePage), csp: csp}
}

func (f *Frame) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		fail(w, http.StatusMethodNotAllowed, "Use GET.")
		return
	}
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Content-Security-Policy", f.csp)
	h.Set("X-Frame-Options", "DENY")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	// The same bytes for every build of this server; revalidated so an
	// upgraded server never pairs with a cached page from the last one.
	h.Set("Cache-Control", "no-cache")
	if r.Method == http.MethodHead {
		return
	}
	_, _ = w.Write(f.page)
}
