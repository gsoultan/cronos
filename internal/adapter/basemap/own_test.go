// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for own.go and backdrop.go.

package basemap

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/gsoultan/cronos/internal/app/run"
	"github.com/gsoultan/cronos/internal/core/definition"
)

// tileServer stands in for TileServer GL: a solid tile per style, at 512
// pixels for @2x and 256 otherwise, and nothing outside zoom 0–14.
type tileServer struct {
	*httptest.Server
	asked atomic.Int64
	paths chan string
}

var shades = map[string]color.RGBA{
	"light": {R: 0xf2, G: 0xef, B: 0xe9, A: 0xff},
	"dark":  {R: 0x1c, G: 0x1f, B: 0x24, A: 0xff},
}

func newTileServer(t *testing.T) *tileServer {
	t.Helper()
	s := &tileServer{paths: make(chan string, 1024)}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.asked.Add(1)
		select {
		case s.paths <- r.URL.Path:
		default:
		}
		var style, file string
		var z, x int
		parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/styles/"), "/")
		if len(parts) != 4 {
			http.NotFound(w, r)
			return
		}
		style, file = parts[0], parts[3]
		if _, err := fmt.Sscanf(parts[1]+" "+parts[2], "%d %d", &z, &x); err != nil || z > 14 {
			http.NotFound(w, r)
			return
		}
		shade, ok := shades[style]
		if !ok {
			http.NotFound(w, r)
			return
		}
		edge := 256
		if strings.HasSuffix(file, "@2x.png") {
			edge = 512
		}
		img := image.NewRGBA(image.Rect(0, 0, edge, edge))
		for i := range img.Pix {
			img.Pix[i] = []uint8{shade.R, shade.G, shade.B, shade.A}[i%4]
		}
		w.Header().Set("Content-Type", "image/png")
		_ = png.Encode(w, img)
	}))
	t.Cleanup(s.Close)
	return s
}

func (s *tileServer) own(t *testing.T) *Own {
	t.Helper()
	o, err := NewOwn(OwnConfig{URL: s.URL + "/styles/{style}/{z}/{x}/{y}{r}.png", MaxZoom: 14})
	if err != nil {
		t.Fatal(err)
	}
	return o
}

func TestNewOwnRefusesAURLItCannotFillIn(t *testing.T) {
	for _, tc := range []struct{ name, url string }{
		{"empty", ""},
		{"not http", "ftp://tiles.internal/{z}/{x}/{y}.png"},
		{"no host", "http:///{z}/{x}/{y}.png"},
		{"no zoom", "http://tiles.internal/{x}/{y}.png"},
		{"no row", "http://tiles.internal/{z}/{x}.png"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := NewOwn(OwnConfig{URL: tc.url}); err == nil {
				t.Errorf("NewOwn(%q) = nil error", tc.url)
			}
		})
	}
}

func TestNewOwnDefaultsTheCreditAndTheDepth(t *testing.T) {
	o, err := NewOwn(OwnConfig{URL: "http://tiles:8080/styles/{style}/{z}/{x}/{y}{r}.png"})
	if err != nil {
		t.Fatal(err)
	}
	if o.attribution != DefaultOwnAttribution {
		t.Errorf("attribution = %q, want the OpenMapTiles credit", o.attribution)
	}
	if o.maxZoom != 18 {
		t.Errorf("maxZoom = %d, want 18", o.maxZoom)
	}
}

func TestSelfHostedTilesArePathsOnThisServer(t *testing.T) {
	s := newTileServer(t)
	r, _ := resolver(nil)
	r.WithOwn(s.own(t))
	tiles, err := r.Tiles(context.Background(), definition.Basemap{Provider: definition.SelfHosted}, around)
	if err != nil {
		t.Fatal(err)
	}
	if tiles.URL != "/v1/tiles/light/{z}/{x}/{y}.png" || tiles.URL2x != "/v1/tiles/light/{z}/{x}/{y}@2x.png" {
		t.Errorf("url = %q, url2x = %q: the reader's browser must ask cronosd, not the tile server",
			tiles.URL, tiles.URL2x)
	}
	if strings.Contains(tiles.URL, s.URL) {
		t.Errorf("the tile server's own address reached the viewer: %q", tiles.URL)
	}
	if tiles.Attribution != DefaultOwnAttribution || tiles.MaxZoom != 14 {
		t.Errorf("attribution = %q, maxZoom = %d", tiles.Attribution, tiles.MaxZoom)
	}
}

func TestSelfHostedAutoCarriesTheDarkStyle(t *testing.T) {
	s := newTileServer(t)
	r, _ := resolver(nil)
	r.WithOwn(s.own(t))
	tiles, err := r.Tiles(context.Background(),
		definition.Basemap{Provider: definition.SelfHosted, Style: definition.AutoStyle}, around)
	if err != nil {
		t.Fatal(err)
	}
	if tiles.URL != "/v1/tiles/light/{z}/{x}/{y}.png" || tiles.Dark == nil ||
		tiles.Dark.URL != "/v1/tiles/dark/{z}/{x}/{y}.png" {
		t.Errorf("tiles = %+v, dark = %+v", tiles, tiles.Dark)
	}
}

func TestSelfHostedWithoutATileServerSaysSo(t *testing.T) {
	r, logs := resolver(nil)
	_, err := r.Tiles(context.Background(), definition.Basemap{Provider: definition.SelfHosted}, around)
	var u run.Unavailable
	if !errors.As(err, &u) {
		t.Fatalf("err = %v, want Unavailable", err)
	}
	if !strings.Contains(logs.String(), "CRONOS_TILES_URL") {
		t.Errorf("the log does not name the setting to fix: %s", logs.String())
	}
}

func TestTileIsAskedOnceAndCached(t *testing.T) {
	s := newTileServer(t)
	o := s.own(t)
	for range 3 {
		tile, err := o.Tile(context.Background(), "dark", 3, 4, 2, true)
		if err != nil {
			t.Fatal(err)
		}
		if tile.Type != "image/png" || len(tile.Body) == 0 {
			t.Fatalf("tile = %q, %d bytes", tile.Type, len(tile.Body))
		}
	}
	if n := s.asked.Load(); n != 1 {
		t.Errorf("the tile server was asked %d times, want 1", n)
	}
	if p := <-s.paths; p != "/styles/dark/3/4/2@2x.png" {
		t.Errorf("asked for %q", p)
	}
}

func TestTileRefusesWhatTheServerDoesNotPublish(t *testing.T) {
	s := newTileServer(t)
	o := s.own(t)
	for _, tc := range []struct {
		name          string
		style         string
		z, x, y       int
		askedOfServer bool
	}{
		{"auto is not a style", definition.AutoStyle, 1, 0, 0, false},
		{"a path in the style", "../admin", 1, 0, 0, false},
		{"deeper than the server", "light", 15, 0, 0, false},
		{"off the world", "light", 2, 4, 0, false},
		{"negative", "light", 2, -1, 0, false},
		{"a style the server lacks", "satellite", 2, 0, 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := s.asked.Load()
			_, err := o.Tile(context.Background(), tc.style, tc.z, tc.x, tc.y, false)
			if !errors.Is(err, ErrNoTile) {
				t.Errorf("err = %v, want ErrNoTile", err)
			}
			if asked := s.asked.Load() > before; asked != tc.askedOfServer {
				t.Errorf("asked the tile server = %t, want %t", asked, tc.askedOfServer)
			}
		})
	}
}

func TestTileRefusesAnAnswerThatIsNotAPicture(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<h1>login</h1>"))
	}))
	defer srv.Close()
	o, err := NewOwn(OwnConfig{URL: srv.URL + "/{style}/{z}/{x}/{y}.png"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := o.Tile(context.Background(), "light", 1, 0, 0, false); err == nil || errors.Is(err, ErrNoTile) {
		t.Errorf("err = %v, want an error that is not ErrNoTile", err)
	}
}

func TestBackdropIsTheBoxInTheLightStyle(t *testing.T) {
	s := newTileServer(t)
	r, _ := resolver(nil)
	r.WithOwn(s.own(t))
	d, err := r.Backdrop(context.Background(),
		definition.Basemap{Provider: definition.SelfHosted, Style: definition.AutoStyle}, around)
	if err != nil {
		t.Fatal(err)
	}
	if d == nil || d.Attribution != DefaultOwnAttribution {
		t.Fatalf("backdrop = %+v", d)
	}
	img, err := jpeg.Decode(bytes.NewReader(d.Image))
	if err != nil {
		t.Fatalf("not a JPEG: %v", err)
	}
	b := img.Bounds()
	// The box's own shape: a picture of exactly what the marks are placed in.
	want := (around.MaxX - around.MinX) / (around.MaxY - around.MinY)
	if got := float64(b.Dx()) / float64(b.Dy()); got < want*0.97 || got > want*1.03 {
		t.Errorf("aspect = %.3f, want %.3f", got, want)
	}
	// Twice the density of a screen map about paperWidth across.
	if b.Dx() < int(paperWidth) || b.Dx() > int(4*paperWidth) {
		t.Errorf("width = %d px", b.Dx())
	}
	// A page is white: auto prints light.
	r8, g8, b8, _ := img.At(b.Dx()/2, b.Dy()/2).RGBA()
	if r8>>8 < 0xd0 || g8>>8 < 0xd0 || b8>>8 < 0xd0 {
		t.Errorf("centre = %d,%d,%d, want the light style", r8>>8, g8>>8, b8>>8)
	}
	asked := s.asked.Load()
	again, err := r.Backdrop(context.Background(),
		definition.Basemap{Provider: definition.SelfHosted, Style: "light"}, around)
	if err != nil || again != d {
		t.Errorf("the same box was drawn again (err %v)", err)
	}
	if s.asked.Load() != asked {
		t.Errorf("the tile server was asked again for a box already drawn")
	}
}

func TestBackdropIsOnlyTheDeploymentsOwn(t *testing.T) {
	s := newTileServer(t)
	r, _ := resolver(nil)
	r.WithOwn(s.own(t))
	d, err := r.Backdrop(context.Background(), definition.Basemap{Provider: definition.OpenStreetMap}, around)
	if d != nil || err != nil {
		t.Errorf("an OpenStreetMap basemap was printed: %v, %v", d, err)
	}
	if s.asked.Load() != 0 {
		t.Errorf("the tile server was asked")
	}
}

func TestBackdropAcrossTheAntimeridianWrapsTheColumns(t *testing.T) {
	s := newTileServer(t)
	o := s.own(t)
	// Fiji, past x = 1.
	box := run.Bounds{MinX: 0.995, MinY: 0.55, MaxX: 1.004, MaxY: 0.558}
	if _, err := o.backdrop(context.Background(), "light", box); err != nil {
		t.Fatal(err)
	}
	close(s.paths)
	for p := range s.paths {
		var z, x int
		if _, err := fmt.Sscanf(strings.TrimPrefix(p, "/styles/light/"), "%d/%d", &z, &x); err != nil {
			t.Fatalf("path %q", p)
		}
		if x < 0 || x >= 1<<z {
			t.Errorf("asked for column %d at zoom %d", x, z)
		}
	}
}

func TestBackdropWithNothingToDrawIsAnError(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()
	o, err := NewOwn(OwnConfig{URL: srv.URL + "/{style}/{z}/{x}/{y}.png"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := o.backdrop(context.Background(), "light", around); err == nil {
		t.Error("a tile server answering nothing printed a blank backdrop")
	}
}

func TestZoomForCapsTheTiles(t *testing.T) {
	for _, tc := range []struct {
		name string
		w, h float64
	}{
		{"a city", 0.0005, 0.0004},
		{"a country", 0.013, 0.012},
		{"a tall, narrow strip", 0.0004, 0.05},
		{"the world", 1, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			z := zoomFor(tc.w, tc.h, 18)
			n := float64(int(1) << z)
			if z < 0 || z > 18 {
				t.Fatalf("zoom %d", z)
			}
			if tiles := (int(tc.w*n) + 2) * (int(tc.h*n) + 2); z > 0 && tiles > mostTiles {
				t.Errorf("zoom %d stitches %d tiles", z, tiles)
			}
		})
	}
	if z := zoomFor(0.00001, 0.00001, 12); z != 12 {
		t.Errorf("a box smaller than the server's deepest zoom gets zoom %d, want 12", z)
	}
}
