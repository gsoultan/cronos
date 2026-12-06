// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// front is the worker's front door: it reads the host a viewer asked for and
// passes the request to that organization's process, or to nobody.

package workerd

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync"

	"github.com/gsoultan/cronos/internal/core/worker"
)

// front routes by host.
type front struct {
	mu     sync.RWMutex
	hosts  map[string]string // host → organization
	routes map[string]*httputil.ReverseProxy
	// portal is the viewing portal, or nil where none is installed.
	portal http.Handler
}

func newFront(portal http.Handler) *front {
	return &front{hosts: map[string]string{}, routes: map[string]*httputil.ReverseProxy{},
		portal: portal}
}

// route sends an organization's traffic to addr, or nowhere when addr is "".
func (f *front) route(org, addr string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if addr == "" {
		delete(f.routes, org)
		return
	}
	target := &url.URL{Scheme: "http", Host: addr}
	proxy := httputil.NewSingleHostReverseProxy(target)
	proxy.ErrorHandler = func(w http.ResponseWriter, _ *http.Request, _ error) {
		http.Error(w, "This organization's reports are restarting. Try again in a moment.",
			http.StatusServiceUnavailable)
	}
	f.routes[org] = proxy
}

// serve replaces which host belongs to which organization.
func (f *front) serve(serves []worker.Serve) {
	hosts := map[string]string{}
	for _, s := range serves {
		if s.Host != "" {
			hosts[s.Host] = s.Org
		}
	}
	f.mu.Lock()
	f.hosts = hosts
	f.mu.Unlock()
}

/*
ServeHTTP answers for the host's organization and no other.

The host is the only input. A header, a path or a token naming another
organization changes nothing here: it reaches the process the host belongs to,
which serves only its own organization and refuses the rest.
*/
func (f *front) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.RLock()
	org, known := f.hosts[worker.Normal(r.Host)]
	proxy := f.routes[org]
	f.mu.RUnlock()
	switch {
	case !known:
		http.Error(w, "No reports are served at this address.", http.StatusNotFound)
	case f.portal != nil && !api(r.URL.Path):
		f.portal.ServeHTTP(w, r)
	case proxy == nil:
		http.Error(w, "This organization's reports are starting. Try again in a moment.",
			http.StatusServiceUnavailable)
	default:
		proxy.ServeHTTP(w, r)
	}
}
