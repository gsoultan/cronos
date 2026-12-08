// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Backdrop stitches the deployment's own tiles under a printed map's box.

package basemap

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"image/jpeg"
	_ "image/png" // the tile server's tiles
	"math"
	"sync"

	"github.com/gsoultan/cronos/internal/app/run"
	"github.com/gsoultan/cronos/internal/core/definition"
)

const (
	// paperWidth is how wide a printed map is in the tiles' own pixels — CSS
	// pixels, the tiles being fetched at twice the density. About the width a
	// map is read at on a screen, so its labels are the size a screen sets
	// them, which on a page 180mm wide is about seven points.
	paperWidth = 760.0
	// mostTiles caps the tiles one picture is stitched from. A tall, narrow
	// map at a deep zoom can ask for more; it is drawn a zoom shallower.
	mostTiles = 48
	// fetching is how many tiles are asked for at once.
	fetching = 8
)

/*
Backdrop stitches the tiles under around into one picture for paper.

Only the deployment's own tile server's, and only where it is set up: any other
basemap answers nil, which prints the map over paper as it always was. A tile
server that cannot be reached is logged and answered with an error, which does
the same — a statement is not held back for its streets.

Light whatever the style: a page is white. A map whose author asked for the
dark style is printed over it, because that is the map they chose.
*/
func (r *Resolver) Backdrop(ctx context.Context, b definition.Basemap, around run.Bounds) (*run.Backdrop, error) {
	if b.Provider != definition.SelfHosted || r.own == nil {
		return nil, nil
	}
	style := b.Styled()
	if style == definition.AutoStyle {
		style, _ = b.Provider.Themes()
	}
	d, err := r.own.backdrop(ctx, style, around)
	if err != nil {
		r.warn("backdrop:"+style, "map printed without its basemap", "provider", b.Provider,
			"style", style, "err", err)
		return nil, err
	}
	return d, nil
}

// backdrop is the picture of style under around, made once per box: a burst
// prints the same map for every recipient.
func (o *Own) backdrop(ctx context.Context, style string, around run.Bounds) (*run.Backdrop, error) {
	w, h := around.MaxX-around.MinX, around.MaxY-around.MinY
	if w <= 0 || h <= 0 {
		return nil, errors.New("an empty box")
	}
	z := zoomFor(w, h, o.maxZoom)
	key := fmt.Sprintf("%s/%d/%g/%g/%g/%g", style, z, around.MinX, around.MinY, around.MaxX, around.MaxY)
	if d, ok := o.backdrops.get(key); ok {
		return d, nil
	}
	img, err := o.stitch(ctx, style, z, around)
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	if err := jpeg.Encode(&out, img, &jpeg.Options{Quality: 84}); err != nil {
		return nil, err
	}
	d := &run.Backdrop{Image: out.Bytes(), Attribution: o.attribution}
	o.backdrops.put(key, d)
	return d, nil
}

// zoomFor is the zoom at which a box w by h of the world is about paperWidth
// tiles' pixels wide, no deeper than the server goes and shallow enough that
// it is stitched from at most mostTiles tiles.
func zoomFor(w, h float64, deepest int) int {
	z := int(math.Round(math.Log2(paperWidth / (w * 256))))
	z = max(0, min(z, deepest))
	for z > 0 {
		n := float64(int(1) << z)
		across := math.Floor(w*n) + 2
		down := math.Floor(h*n) + 2
		if across*down <= mostTiles {
			break
		}
		z--
	}
	return z
}

/*
stitch draws the tiles of style at zoom z under around, cropped to exactly the
box the printed map's marks are placed in. The tiles are fetched at twice the
density, so the picture is about twice paperWidth across: sharp at the size a
page prints it.

A tile the server does not have is left blank. Every tile missing is an error:
a tile server answering nothing is a setting wrong, not a blank sea.
*/
func (o *Own) stitch(ctx context.Context, style string, z int, around run.Bounds) (image.Image, error) {
	n := float64(int(1) << z)
	const edge = 512 // a tile fetched at twice the density
	x0, x1 := int(math.Floor(around.MinX*n)), int(math.Ceil(around.MaxX*n))-1
	y0, y1 := int(math.Floor(around.MinY*n)), int(math.Ceil(around.MaxY*n))-1
	x1, y1 = max(x0, x1), max(y0, y1)
	canvas := image.NewRGBA(image.Rect(0, 0, (x1-x0+1)*edge, (y1-y0+1)*edge))
	draw.Draw(canvas, canvas.Bounds(), image.White, image.Point{}, draw.Src)

	// x is the tile's column and col where it is drawn: past the
	// antimeridian the two differ.
	type job struct{ x, col, y int }
	jobs := make(chan job)
	var (
		mu    sync.Mutex
		drawn int
		fault error
		wg    sync.WaitGroup
	)
	for range fetching {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				t, err := o.Tile(ctx, style, z, j.x, j.y, true)
				if err != nil {
					if !errors.Is(err, ErrNoTile) {
						mu.Lock()
						fault = err
						mu.Unlock()
					}
					continue
				}
				img, _, err := image.Decode(bytes.NewReader(t.Body))
				if err != nil {
					mu.Lock()
					fault = fmt.Errorf("tile %d/%d/%d: %w", z, j.x, j.y, err)
					mu.Unlock()
					continue
				}
				at := image.Pt((j.col-x0)*edge, (j.y-y0)*edge)
				// A server that ignores @2x answers 256-pixel tiles; they are
				// drawn scaled up rather than in a quarter of their place.
				src := scaledTo(img, edge)
				mu.Lock()
				draw.Draw(canvas, image.Rectangle{Min: at, Max: at.Add(image.Pt(edge, edge))}, src,
					src.Bounds().Min, draw.Src)
				drawn++
				mu.Unlock()
			}
		}()
	}
	// x wraps at the antimeridian; y does not, and a box never crosses a pole.
	wrap := int(n)
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			jobs <- job{x: ((x % wrap) + wrap) % wrap, col: x, y: y}
		}
	}
	close(jobs)
	wg.Wait()
	if drawn == 0 {
		if fault != nil {
			return nil, fault
		}
		return nil, errors.New("the tile server has no tiles for this map")
	}
	// The box in the canvas's pixels.
	scale := n * edge
	crop := image.Rect(
		int(math.Round(around.MinX*scale))-x0*edge, int(math.Round(around.MinY*scale))-y0*edge,
		int(math.Round(around.MaxX*scale))-x0*edge, int(math.Round(around.MaxY*scale))-y0*edge)
	return canvas.SubImage(crop.Intersect(canvas.Bounds())), nil
}

// scaledTo is img at edge pixels square, by nearest neighbour; img itself
// when it already is.
func scaledTo(img image.Image, edge int) image.Image {
	b := img.Bounds()
	if b.Dx() == edge && b.Dy() == edge {
		return img
	}
	out := image.NewRGBA(image.Rect(0, 0, edge, edge))
	for y := range edge {
		for x := range edge {
			out.Set(x, y, img.At(b.Min.X+x*b.Dx()/edge, b.Min.Y+y*b.Dy()/edge))
		}
	}
	return out
}

// backdropCache keeps the last few pictures made.
type backdropCache struct {
	mu    sync.Mutex
	most  int
	keys  []string
	drawn map[string]*run.Backdrop
}

func newBackdropCache(most int) *backdropCache {
	return &backdropCache{most: most, drawn: map[string]*run.Backdrop{}}
}

func (c *backdropCache) get(key string) (*run.Backdrop, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	d, ok := c.drawn[key]
	return d, ok
}

func (c *backdropCache) put(key string, d *run.Backdrop) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.drawn[key]; ok {
		return
	}
	if len(c.keys) >= c.most {
		delete(c.drawn, c.keys[0])
		c.keys = c.keys[1:]
	}
	c.keys = append(c.keys, key)
	c.drawn[key] = d
}
