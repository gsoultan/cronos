// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// BasemapProvider names a tile source whose terms cronos knows.

package definition

import "regexp"

// BasemapProvider names a tile source whose terms cronos knows.
//
// A closed set, like ChartType. What a provider needs is more than a URL —
// Google mints a session before it serves a tile, Mapbox bills a token per
// request, and each requires a logo and a credit line in its own wording — so
// adding one is code in internal/adapter/basemap rather than a string an
// author can make up.
type BasemapProvider string

const (
	// OpenStreetMap is the OpenStreetMap Foundation's standard tile layer.
	// No key, and a usage policy that forbids heavy use: right for a demo and
	// a low-traffic internal report, wrong for an embedded product at volume.
	OpenStreetMap BasemapProvider = "openstreetmap"
	// Mapbox is Mapbox's raster tiles, rendered from one of its styles or
	// from a style somebody made in Mapbox Studio.
	Mapbox BasemapProvider = "mapbox"
	// GoogleMaps is the Google Maps Platform Map Tiles API.
	GoogleMaps BasemapProvider = "google"
	// SelfHosted is the deployment's own tile server — OpenStreetMap data
	// rendered by something like TileServer GL — configured once by the
	// operator and served to readers through cronosd. No key, no usage
	// policy but the operator's, nobody else's servers in a reader's network
	// tab, and, the tiles being the operator's to print, a basemap on paper.
	SelfHosted BasemapProvider = "self-hosted"
)

var basemapProviders = []BasemapProvider{OpenStreetMap, Mapbox, GoogleMaps, SelfHosted}

// providerStyles is each provider's styles, default first.
var providerStyles = map[BasemapProvider][]string{
	OpenStreetMap: {"standard"},
	Mapbox: {
		"streets", "outdoors", "light", "dark", "satellite", "satellite-streets",
		"navigation-day", "navigation-night", AutoStyle,
	},
	// dark is the roadmap in night colours: Google draws no dark map of its
	// own, and a styled session is how its tiles take one.
	GoogleMaps: {"roadmap", "satellite", "terrain", "hybrid", "dark", AutoStyle},
	// The styles the tile server publishes are the operator's to name; these
	// are the two the example setup ships, and auto chooses between them.
	// Any other id the server has is accepted too — see ownStyle.
	SelfHosted: {"light", "dark", AutoStyle},
}

// AutoStyle follows the theme a map is drawn in: the provider's light map
// under a light page and its dark one under a dark page. A provider with no
// dark map — OpenStreetMap's tile servers draw one look — has no auto.
const AutoStyle = "auto"

// Themes are the styles auto chooses between: light first, then dark.
func (p BasemapProvider) Themes() (light, dark string) {
	switch p {
	case Mapbox:
		return "light", "dark"
	case GoogleMaps:
		return "roadmap", "dark"
	case SelfHosted:
		return "light", "dark"
	}
	return "", ""
}

// studioStyle is a Mapbox Studio style id, owner/style.
var studioStyle = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*/[A-Za-z0-9_-]+$`)

// ownStyle is a style id on the deployment's own tile server: one path
// segment, because it is filled into the server's URL.
var ownStyle = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)

// Valid reports whether p is a provider cronos can draw.
func (p BasemapProvider) Valid() bool {
	_, ok := providerStyles[p]
	return ok
}

// Title is the provider's name as its owner writes it, for a sentence.
func (p BasemapProvider) Title() string {
	switch p {
	case OpenStreetMap:
		return "OpenStreetMap"
	case Mapbox:
		return "Mapbox"
	case GoogleMaps:
		return "Google Maps"
	case SelfHosted:
		return "Self-hosted maps"
	}
	return string(p)
}

// DefaultStyle is what the provider draws when the author names no style.
func (p BasemapProvider) DefaultStyle() string {
	if s := providerStyles[p]; len(s) > 0 {
		return s[0]
	}
	return ""
}

// Styles reports whether the provider has style s.
func (p BasemapProvider) Styles(s string) bool {
	for _, k := range providerStyles[p] {
		if s == k {
			return true
		}
	}
	return p == Mapbox && studioStyle.MatchString(s) || p == SelfHosted && ownStyle.MatchString(s)
}

// StyleNames lists the provider's named styles, for an error message or a
// form.
func (p BasemapProvider) StyleNames() []string {
	return append([]string(nil), providerStyles[p]...)
}

// DefaultKey is the secret a provider's key is read from when a basemap does
// not name one — CRONOS_SECRET_MAPBOX_TOKEN and CRONOS_SECRET_GOOGLE_MAPS_KEY
// in an environment. Empty for a provider that takes no key.
//
// One name per provider rather than a setting per report, because a
// deployment has one Mapbox account far more often than it has several, and
// "set this variable" is the whole of the instructions that way.
func (p BasemapProvider) DefaultKey() string {
	switch p {
	case Mapbox:
		return "mapbox-token"
	case GoogleMaps:
		return "google-maps-key"
	}
	return ""
}

// KeyPrefix is how the secret behind the provider's key must be named — see
// TileKeyPrefix for why a basemap cannot name any secret it likes.
func (p BasemapProvider) KeyPrefix() string {
	if p.DefaultKey() == "" {
		return ""
	}
	return string(p) + "-"
}

// BasemapProviderNames lists every provider, for an error message or a form.
func BasemapProviderNames() []string {
	out := make([]string, len(basemapProviders))
	for i, p := range basemapProviders {
		out[i] = string(p)
	}
	return out
}
