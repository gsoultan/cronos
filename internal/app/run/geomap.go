// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// GeoMap is everything a map block draws.

package run

// GeoMap is everything a map block draws.
//
// One payload with a list per layer, rather than a payload per layer, because
// a map is one query: the rows that shade a region are the rows that place its
// dots, and splitting them would mean a viewer reconciling two lists that came
// from the same GROUP BY.
type GeoMap struct {
	// Bounds is the world-unit box to fit, already padded.
	Bounds Bounds `json:"bounds"`
	// Layers is what to draw, bottom to top. The viewer draws what it knows
	// and ignores the rest, which is how a map gains a layer without every
	// pinned copy of the bundle breaking.
	Layers []string `json:"layers"`

	// Never omitempty, for the reason Block.Series is not: a client should
	// never have to tell an absent list from an empty one, and the emptiest
	// report is the one most likely to be the first to arrive.
	Shapes  []Shape  `json:"shapes"`
	Markers []Marker `json:"markers"`
	Arcs    []Arc    `json:"arcs"`
	Legend  []Legend `json:"legend"`

	// Lines are the line layer's routes and Hexes the hexbin layer's cells.
	// Shapes as far as a viewer is concerned — a label, a path, a value and a
	// step of the ramp — kept apart because one is stroked and one is filled,
	// and a viewer telling them apart by parsing the path would be guessing.
	// Omitted when empty, unlike the four above: a viewer that predates them
	// has no use for the key, and one that knows them reads a missing list as
	// an empty one.
	Lines []Shape `json:"lines,omitempty"`
	Hexes []Shape `json:"hexes,omitempty"`
	// Land is the outlines of the countries in view that a countries map
	// does not shade, drawn plain under it: paths only, with no label or
	// value, because they are where the data is not.
	Land []string `json:"land,omitempty"`
	// Keys name the colours when points are coloured by category.
	Keys []MapKey `json:"keys,omitempty"`
	// Ramp is "diverging" when the shaded layers take two hues either side
	// of a midpoint — the legend's steps below it cool, from it up warm —
	// and empty for the one-hue ramp every viewer already draws.
	Ramp string `json:"ramp,omitempty"`
	// RadiusKm is how far a radius layer reaches around each place, Labels
	// whether the map names its regions and places on itself, and Animate
	// whether its flows move — each as the author set it.
	RadiusKm float64 `json:"radiusKm,omitempty"`
	Labels   bool    `json:"labels,omitempty"`
	Animate  bool    `json:"animate,omitempty"`
	// Frames are a timed map's periods, earliest first, as a reader reads
	// them — each mark's Frames are its value in those it had rows in, keyed
	// by the period's place here — and FrameLegend what a period's shades
	// mean: one set for every period, so a colour means one value in all of
	// them. The marks themselves are every period together.
	Frames      []string `json:"frames,omitempty"`
	FrameLegend []Legend `json:"frameLegend,omitempty"`

	// Tiles is the basemap, when the author asked for one and it could be
	// drawn.
	Tiles *Tiles `json:"tiles,omitempty"`
	// Note says why a basemap the author asked for is not under the data,
	// in words fit for whoever is reading the report. The data is drawn
	// either way: a map without its streets is a lesser map, and a map
	// withheld because a key expired is no map at all.
	Note string `json:"note,omitempty"`
	// Partial says the map was drawn from the first rows of more than it
	// could hold, and what that costs: the rest are not on it, and a total
	// folded from its points — a region's, a hexagon's — counts only those.
	// A map cut at the cap looked like the whole of its data until this.
	Partial string `json:"partial,omitempty"`

	// Cells are the places of a map too large to send one by one, gathered
	// into a grid fine enough for the depth it opens at. Nil for a map that
	// fits, whose places are Markers as they always were.
	Cells *Cells `json:"cells,omitempty"`
	// Places is how many places a large map holds — the number no list in
	// this payload is long enough to count.
	Places int `json:"places,omitempty"`
	// Detail is how a viewer asks for the part of a large map in view, at
	// the depth it is looking at. Nil for a map that fits.
	Detail *Detail `json:"detail,omitempty"`
	// Pick and Area are the report filters this map can set — a click on a
	// region, and the view it is zoomed to. Nil where the report has none.
	Pick *MapPick `json:"pick,omitempty"`
	Area *MapArea `json:"area,omitempty"`

	// Overlays are other datasets drawn over this map, bottom to top, each a
	// map of its own — its layers, its legend, its own large-map detail —
	// and Title is what an overlay's legend is headed with.
	Overlays []*GeoMap `json:"overlays,omitempty"`
	Title    string    `json:"title,omitempty"`

	// backdrop is the basemap for paper, where the deployment may print it —
	// see Backdrops. Never on the wire: a browser draws the tiles itself.
	backdrop *Backdrop
	// cut is whether the map's own query had more rows than a map holds,
	// which is the moment it is asked again as a large one.
	cut bool
	// categories are a large map's, most common first — the order its
	// colours were given in, which every view of it is coloured by.
	categories []string
}
