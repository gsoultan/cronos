// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for metrics.go.

package api_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gsoultan/cronos/internal/adapter/api"
)

// The exposition has to be the format everything already scrapes, and the
// labels have to be bounded. Both are easy to get almost right.
func TestTheExpositionIsScrapableAndBounded(t *testing.T) {
	m := api.NewMetrics()
	m.Request("/v1/reports/{name}", 200, 120*time.Millisecond)
	m.Request("/v1/reports/{name}", 200, 900*time.Millisecond)
	m.Request("/v1/reports/{name}", 404, 3*time.Millisecond)
	m.Run("partial", 812, 810)

	rec := httptest.NewRecorder()
	m.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/metrics", nil))
	body := rec.Body.String()

	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/plain") {
		t.Fatalf("content type %q", ct)
	}
	for _, want := range []string{
		`cronos_requests_total{route="/v1/reports/{name}",status="200"} 2`,
		`cronos_requests_total{route="/v1/reports/{name}",status="404"} 1`,
		`cronos_request_duration_seconds_count{route="/v1/reports/{name}"} 3`,
		`cronos_runs_total{result="partial"} 1`,
		// Counted rather than derived: "how many customers did not get theirs"
		// is the alert, and making somebody subtract two series to ask it is
		// how the alert does not get written.
		`cronos_deliveries_total{result="failed"} 2`,
		`cronos_deliveries_total{result="delivered"} 810`,
		"# TYPE cronos_requests_total counter",
		"# TYPE cronos_request_duration_seconds histogram",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("missing:\n  %s\ngot:\n%s", want, body)
		}
	}
}

// Buckets are cumulative in this format: a 120ms request counts in every
// bucket at or above it. Getting this wrong produces a histogram that renders
// and is wrong, which is worse than one that does not render.
func TestBucketsAreCumulative(t *testing.T) {
	m := api.NewMetrics()
	m.Request("/x", 200, 120*time.Millisecond)

	rec := httptest.NewRecorder()
	m.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/metrics", nil))
	body := rec.Body.String()

	for _, want := range []string{
		`cronos_request_duration_seconds_bucket{route="/x",le="0.1"} 0`,
		`cronos_request_duration_seconds_bucket{route="/x",le="0.25"} 1`,
		`cronos_request_duration_seconds_bucket{route="/x",le="+Inf"} 1`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %s in:\n%s", want, body)
		}
	}
}

// A path carries a report name. One series per report is one series per
// customer of our customer — a cardinality explosion, and in a shared
// monitoring system a list of who they sell to.
func TestAnUnmatchedPathDoesNotBecomeItsOwnSeries(t *testing.T) {
	counted := api.NewMetrics()
	h := api.NewObserved(http.NotFoundHandler(), logger(&bytes.Buffer{})).WithMetrics(counted)

	for _, path := range []string{"/wp-admin", "/.env", "/api/v2/whatever"} {
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, path, nil))
	}

	rec := httptest.NewRecorder()
	counted.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/metrics", nil))
	body := rec.Body.String()

	if !strings.Contains(body, `cronos_requests_total{route="unmatched",status="404"} 3`) {
		t.Fatalf("scanned paths were not folded together:\n%s", body)
	}
	for _, path := range []string{"wp-admin", ".env"} {
		if strings.Contains(body, path) {
			t.Errorf("%q became a series", path)
		}
	}
}

/*
Metrics can be kept off the public API.

The exposition is not customer data — no report names, no addresses — but it is
a running commentary on somebody's business: which routes are used and how
often, how many scheduled runs failed, how many deliveries did not arrive. On an
API that browsers and an ISV's application reach by design, that is readable by
anybody who can reach it, which was everybody.

The admin key would be the wrong answer: it can publish definitions, and a
Prometheus scraper should not hold a credential that can. So the control is an
address of its own — see CRONOS_METRICS_ADDR — and this is the half of it that
lives here: the route comes off this mux when the deployment says so.
*/
func TestMetricsCanBeServedElsewhere(t *testing.T) {
	for _, elsewhere := range []bool{false, true} {
		h := api.Routes(api.Deps{
			Log: quiet(), Metrics: api.NewMetrics(), MetricsElsewhere: elsewhere,
			Org: "acme", Project: "finance",
		})
		r := httptest.NewRequest(http.MethodGet, "/v1/metrics", nil)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)

		if elsewhere && w.Code != http.StatusNotFound {
			t.Errorf("metrics were still on the api: %d", w.Code)
		}
		if !elsewhere && w.Code != http.StatusOK {
			t.Errorf("metrics were not served at all: %d", w.Code)
		}
	}
}

// And the counting happens either way — moving where they are read must not
// stop them being recorded, or an operator who moves them gets a working
// endpoint that answers zero.
func TestMovingMetricsDoesNotStopTheCounting(t *testing.T) {
	m := api.NewMetrics()
	h := api.Routes(api.Deps{
		Log: quiet(), Metrics: m, MetricsElsewhere: true,
		Org: "acme", Project: "finance",
	})
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/v1/health", nil))

	w := httptest.NewRecorder()
	m.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/v1/metrics", nil))
	if !strings.Contains(w.Body.String(), `route="/v1/health"`) {
		t.Fatalf("the request was not counted:\n%s", w.Body.String())
	}
}

/*
TestTheFederationGaugeIsWiredAndHonest covers the one gauge here that is not
meant to be zero.

The other three count failures, so an unwired one reads as good news — which is
why boot wires them and the builders are the only way to set them. This one
counts engines mounted over other people's databases: zero is what a build that
cannot federate reports, and a number that climbs is datasets mounting per query
instead of sharing a mount. Both readings need the series to exist, so it is
emitted whether or not anything wired it.
*/
func TestTheFederationGaugeIsWiredAndHonest(t *testing.T) {
	bare := httptest.NewRecorder()
	api.NewMetrics().ServeHTTP(bare,
		httptest.NewRequest(http.MethodGet, "/v1/metrics", nil))
	for _, want := range []string{
		"# TYPE cronos_federations_mounted gauge",
		"cronos_federations_mounted 0",
	} {
		if !strings.Contains(bare.Body.String(), want) {
			t.Errorf("an unwired build does not emit %q", want)
		}
	}

	rec := httptest.NewRecorder()
	api.NewMetrics().CountingFederations(func() int64 { return 3 }).
		ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/metrics", nil))
	if !strings.Contains(rec.Body.String(), "cronos_federations_mounted 3") {
		t.Errorf("the wired count did not reach the exposition:\n%s", rec.Body.String())
	}
}
