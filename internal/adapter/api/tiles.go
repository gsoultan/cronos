// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// TileProxy serves GET /v1/tiles/{style}/{z}/{x}/{y}: the deployment's own
// map tiles, asked of its tile server.

package api

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/gsoultan/cronos/internal/adapter/basemap"
)

// Tiles answers one tile of the deployment's own tile server. basemap.Own is
// the implementation.
type Tiles interface {
	Tile(ctx context.Context, style string, z, x, y int, retina bool) (basemap.Tile, error)
}

/*
TileProxy serves GET /v1/tiles/{style}/{z}/{x}/{y}.png, and {y}@2x.png for a
screen with the density for it.

No token, as the embed script needs none: a tile is a picture of streets,
OpenStreetMap's to begin with, and an <img> cannot carry one. The tile server
behind it stays on the private network; what a caller can reach through here is
one tile at a time of the styles it publishes, at the zooms it renders, under a
limit by address.
*/
type TileProxy struct {
	tiles Tiles
	log   *slog.Logger
}

// NewTileProxy serves t.
func NewTileProxy(t Tiles, log *slog.Logger) *TileProxy { return &TileProxy{tiles: t, log: log} }

func (h *TileProxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		fail(w, http.StatusMethodNotAllowed, "Tiles are read with GET.")
		return
	}
	style := r.PathValue("style")
	z, errZ := strconv.Atoi(r.PathValue("z"))
	x, errX := strconv.Atoi(r.PathValue("x"))
	file := r.PathValue("file")
	retina := strings.HasSuffix(file, "@2x.png")
	y, errY := strconv.Atoi(strings.TrimSuffix(strings.TrimSuffix(file, ".png"), "@2x"))
	if errZ != nil || errX != nil || errY != nil || !strings.HasSuffix(file, ".png") {
		fail(w, http.StatusNotFound, "No such tile.")
		return
	}
	t, err := h.tiles.Tile(r.Context(), style, z, x, y, retina)
	switch {
	case errors.Is(err, basemap.ErrNoTile):
		fail(w, http.StatusNotFound, "No such tile.")
		return
	case err != nil:
		h.log.Warn("map tile unavailable", "err", err)
		fail(w, http.StatusBadGateway, "The map server could not be reached.")
		return
	}
	w.Header().Set("Content-Type", t.Type)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	// A day: the operator rebuilds tiles when the map data is refreshed,
	// which is weeks apart, and a reader panning back should not ask again.
	w.Header().Set("Cache-Control", "public, max-age=86400")
	// Drawn by a host page's <img>, on another origin than this one.
	w.Header().Set("Cross-Origin-Resource-Policy", "cross-origin")
	w.Header().Set("Content-Length", strconv.Itoa(len(t.Body)))
	w.WriteHeader(http.StatusOK)
	if r.Method == http.MethodGet {
		_, _ = w.Write(t.Body)
	}
}
