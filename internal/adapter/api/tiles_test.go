// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for tiles.go.

package api

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gsoultan/cronos/internal/adapter/basemap"
)

type asked struct {
	style   string
	z, x, y int
	retina  bool
}

// fakeTiles answers one tile and remembers what it was asked.
type fakeTiles struct {
	last asked
	err  error
}

func (f *fakeTiles) Tile(_ context.Context, style string, z, x, y int, retina bool) (basemap.Tile, error) {
	f.last = asked{style, z, x, y, retina}
	if f.err != nil {
		return basemap.Tile{}, f.err
	}
	return basemap.Tile{Body: []byte("\x89PNG tile"), Type: "image/png"}, nil
}

func tileMux(t Tiles) *http.ServeMux {
	mux := http.NewServeMux()
	mux.Handle("/v1/tiles/{style}/{z}/{x}/{file}", NewTileProxy(t, slog.New(slog.DiscardHandler)))
	return mux
}

func TestTileProxyServesTheTile(t *testing.T) {
	for _, tc := range []struct {
		path string
		want asked
	}{
		{"/v1/tiles/light/12/2331/1185.png", asked{"light", 12, 2331, 1185, false}},
		{"/v1/tiles/dark/3/4/2@2x.png", asked{"dark", 3, 4, 2, true}},
	} {
		t.Run(tc.path, func(t *testing.T) {
			f := &fakeTiles{}
			rec := httptest.NewRecorder()
			tileMux(f).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d: %s", rec.Code, rec.Body)
			}
			if f.last != tc.want {
				t.Errorf("asked %+v, want %+v", f.last, tc.want)
			}
			h := rec.Result().Header
			if h.Get("Content-Type") != "image/png" || h.Get("X-Content-Type-Options") != "nosniff" {
				t.Errorf("headers = %v", h)
			}
			if h.Get("Cross-Origin-Resource-Policy") != "cross-origin" {
				t.Errorf("an embedding page on another origin could not draw the tile: %v", h)
			}
			if h.Get("Cache-Control") == "" {
				t.Error("no Cache-Control: a reader panning back asks again")
			}
			if body, _ := io.ReadAll(rec.Body); string(body) != "\x89PNG tile" {
				t.Errorf("body = %q", body)
			}
		})
	}
}

func TestTileProxyRefusesWhatIsNotATile(t *testing.T) {
	for _, path := range []string{
		"/v1/tiles/light/a/1/1.png",
		"/v1/tiles/light/1/1/1.jpg",
		"/v1/tiles/light/1/1/x.png",
		"/v1/tiles/light/1/1/1",
	} {
		t.Run(path, func(t *testing.T) {
			f := &fakeTiles{}
			rec := httptest.NewRecorder()
			tileMux(f).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
			if rec.Code != http.StatusNotFound {
				t.Errorf("status = %d, want 404", rec.Code)
			}
			if f.last != (asked{}) {
				t.Errorf("the tile server was asked for %+v", f.last)
			}
		})
	}
}

func TestTileProxyAnswersForTheTileServer(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
		code int
	}{
		{"no such tile", basemap.ErrNoTile, http.StatusNotFound},
		{"server down", errors.New("dial tcp: connection refused"), http.StatusBadGateway},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			tileMux(&fakeTiles{err: tc.err}).ServeHTTP(rec,
				httptest.NewRequest(http.MethodGet, "/v1/tiles/light/1/0/0.png", nil))
			if rec.Code != tc.code {
				t.Errorf("status = %d, want %d", rec.Code, tc.code)
			}
		})
	}
}

func TestTileProxyIsReadOnly(t *testing.T) {
	rec := httptest.NewRecorder()
	tileMux(&fakeTiles{}).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/tiles/light/1/0/0.png", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want 405", rec.Code)
	}
}
