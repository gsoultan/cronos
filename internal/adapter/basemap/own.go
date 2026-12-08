// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Own is the deployment's own tile server, served to readers through cronosd.

package basemap

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gsoultan/cronos/internal/app/run"
	"github.com/gsoultan/cronos/internal/core/definition"
)

// TilePath is where cronosd serves the tiles of its own tile server. The
// viewer fills in {z}, {x} and {y}; a style is one path segment.
const TilePath = "/v1/tiles/"

// ErrNoTile is a tile the server does not have: outside its zoom range, or
// outside the area it was built for. The viewer draws the map without it.
var ErrNoTile = errors.New("basemap: no such tile")

/*
Own is the deployment's own tile server: OpenStreetMap data rendered by
something like TileServer GL, which the operator runs beside cronosd and names
with CRONOS_TILES_URL.

The one basemap cronos proxies. The reasons in doc.go not to — a third party's
terms, a bandwidth bill — are reasons about somebody else's tiles; these are
the operator's, so the tile server can stay on the private network, a reader's
browser talks to nobody but the server that drew the report, and an embedded
report needs no second origin in its host page's Content-Security-Policy. And
being the operator's, they can be printed — see Backdrop.

Rendered tiles are kept in memory, a bounded amount: a map is read by many
readers at the few zoom levels it opens at, and a burst prints the same map
once per recipient.
*/
type Own struct {
	template    string
	attribution string
	maxZoom     int
	client      *http.Client
	cache       *tileCache
	backdrops   *backdropCache
}

// OwnConfig is how the operator described their tile server.
type OwnConfig struct {
	// URL is the server's raster tile template, reachable from cronosd:
	// {style}, {z}, {x} and {y}, and {r} where the server has tiles at twice
	// the density, which it fills with @2x.
	URL string
	// Attribution is the credit line the tiles' data and style require.
	Attribution string
	// MaxZoom is the deepest zoom the server renders.
	MaxZoom int
}

// DefaultOwnAttribution is the credit OpenMapTiles-schema tiles built from
// OpenStreetMap require: Planetiler prints it when it finishes.
const DefaultOwnAttribution = "© OpenMapTiles © OpenStreetMap contributors"

// NewOwn checks c and wires the server it names.
func NewOwn(c OwnConfig) (*Own, error) {
	u, err := url.Parse(strings.NewReplacer("{style}", "s", "{z}", "0", "{x}", "0",
		"{y}", "0", "{r}", "").Replace(c.URL))
	switch {
	case c.URL == "":
		return nil, errors.New("basemap: the tile server's URL is empty")
	case err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "":
		return nil, fmt.Errorf("basemap: tile server URL %q is not an http(s) URL", c.URL)
	}
	for _, p := range []string{"{z}", "{x}", "{y}"} {
		if !strings.Contains(c.URL, p) {
			return nil, fmt.Errorf("basemap: tile server URL %q has no %s", c.URL, p)
		}
	}
	if c.Attribution == "" {
		c.Attribution = DefaultOwnAttribution
	}
	if c.MaxZoom <= 0 || c.MaxZoom > 22 {
		c.MaxZoom = 18
	}
	return &Own{
		template: c.URL, attribution: c.Attribution, maxZoom: c.MaxZoom,
		client:    &http.Client{Timeout: 15 * time.Second},
		cache:     newTileCache(64 << 20),
		backdrops: newBackdropCache(16),
	}, nil
}

// tiles is what the viewer draws: this server's own path, which it serves by
// asking the tile server.
func (o *Own) tiles(b definition.Basemap) *run.Tiles {
	at := TilePath + url.PathEscape(b.Styled()) + "/{z}/{x}/{y}"
	return &run.Tiles{
		URL: at + ".png", URL2x: at + "@2x.png",
		Attribution: o.attribution,
		MaxZoom:     capped(b, o.maxZoom),
		// A path on this server rather than a URL: the portal is served from
		// here, and the embedded viewer puts its server in front of a path.
		TileSize: 256,
	}
}

// Tile is one rendered tile.
type Tile struct {
	Body []byte
	Type string
}

// Tile answers one tile of style, at twice the density when retina is set.
func (o *Own) Tile(ctx context.Context, style string, z, x, y int, retina bool) (Tile, error) {
	n := 1 << z
	switch {
	case !definition.SelfHosted.Styles(style) || style == definition.AutoStyle:
		return Tile{}, ErrNoTile
	case z < 0 || z > o.maxZoom || x < 0 || y < 0 || x >= n || y >= n:
		return Tile{}, ErrNoTile
	}
	key := fmt.Sprintf("%s/%d/%d/%d/%t", style, z, x, y, retina)
	if t, ok := o.cache.get(key); ok {
		return t, nil
	}
	r := ""
	if retina {
		r = "@2x"
	}
	src := strings.NewReplacer("{style}", url.PathEscape(style), "{z}", strconv.Itoa(z),
		"{x}", strconv.Itoa(x), "{y}", strconv.Itoa(y), "{r}", r).Replace(o.template)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, src, nil)
	if err != nil {
		return Tile{}, err
	}
	res, err := o.client.Do(req)
	if err != nil {
		return Tile{}, fmt.Errorf("basemap: tile server: %w", err)
	}
	defer res.Body.Close()
	switch {
	case res.StatusCode == http.StatusNotFound || res.StatusCode == http.StatusNoContent:
		return Tile{}, ErrNoTile
	case res.StatusCode != http.StatusOK:
		return Tile{}, fmt.Errorf("basemap: tile server answered %s for %s", res.Status, key)
	}
	// A tile is tens of kilobytes. A server answering with more is not
	// answering with a tile.
	body, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if err != nil {
		return Tile{}, fmt.Errorf("basemap: tile server: %w", err)
	}
	kind, _, _ := mime.ParseMediaType(res.Header.Get("Content-Type"))
	if !strings.HasPrefix(kind, "image/") {
		return Tile{}, fmt.Errorf("basemap: tile server answered %q for %s, not an image", kind, key)
	}
	t := Tile{Body: body, Type: kind}
	o.cache.put(key, t)
	return t, nil
}
