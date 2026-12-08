// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tiles is the deployment's own map tile server.

package config

import "strconv"

// Tiles is the deployment's own map tile server: OpenStreetMap data rendered
// by something like TileServer GL, which cronosd serves to readers under
// /v1/tiles and prints under maps in PDFs. See "Map basemaps" in
// docs/deploying.md.
type Tiles struct {
	// URL is the server's raster tile template as cronosd reaches it —
	// {style}, {z}, {x}, {y}, and {r} for its @2x tiles. It need not be
	// reachable from a reader's browser: cronosd asks it.
	URL string
	// Attribution is the credit line its tiles require. Empty means the one
	// OpenMapTiles tiles built from OpenStreetMap do.
	Attribution string
	// MaxZoom is the deepest zoom it renders. Zero means 18.
	MaxZoom int
}

// atoi is a whole number setting, zero when unset or not a number.
func atoi(v string) int {
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0
	}
	return n
}
