// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// The countries atlas a map's countries field is drawn from.

package run

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/json"
	"io"
	"slices"
	"strings"
	"sync"
	"unicode"

	unorm "golang.org/x/text/unicode/norm"
)

/*
countriesGz is Natural Earth's 1:50m countries, public domain, built by
scripts/make-countries.py: each country's name, the other names it goes by,
its ISO 3166 codes and its outline.

Carried in the binary, against the rule that geometry is a field, because the
rule asks every author of a sales report to find, load and join a boundary file
before they can colour a map by country — which is what Looker Studio does from
a column of names. The field stays the way to draw anything else: districts,
sales territories, a country's provinces.
*/
//go:embed countries.json.gz
var countriesGz []byte

type country struct {
	Name     string          `json:"name"`
	Names    []string        `json:"names"`
	A2       string          `json:"a2"`
	A3       string          `json:"a3"`
	Geometry json.RawMessage `json:"geometry"`
}

var atlas = sync.OnceValues(func() (map[string]*country, error) {
	z, err := gzip.NewReader(bytes.NewReader(countriesGz))
	if err != nil {
		return nil, err
	}
	raw, err := io.ReadAll(z)
	if err != nil {
		return nil, err
	}
	var all []*country
	if err := json.Unmarshal(raw, &all); err != nil {
		return nil, err
	}
	by := make(map[string]*country, len(all)*5)
	for _, c := range all {
		for _, k := range append([]string{c.Name, c.A2, c.A3}, c.Names...) {
			if k != "" {
				by[countryKey(k)] = c
			}
		}
	}
	for alias, name := range countryAliases {
		if c, ok := by[countryKey(name)]; ok {
			by[countryKey(alias)] = c
		}
	}
	return by, nil
})

/*
countryAliases are the names people write that Natural Earth does not: the
short forms, the older names, the ISO's own spellings. Each maps to a name the
atlas has. A name missing here is said under the map, not guessed at.
*/
var countryAliases = map[string]string{
	"USA": "United States of America", "US": "United States of America",
	"UK": "United Kingdom", "Great Britain": "United Kingdom", "Britain": "United Kingdom",
	"Russian Federation": "Russia", "Korea": "South Korea", "Korea, Republic of": "South Korea",
	"Republic of Korea": "South Korea", "Korea, Democratic People's Republic of": "North Korea",
	"Czech Republic": "Czechia", "Ivory Coast": "Côte d'Ivoire", "Cote d'Ivoire": "Côte d'Ivoire",
	"Viet Nam": "Vietnam", "Lao People's Democratic Republic": "Laos",
	"Syrian Arab Republic": "Syria", "Iran, Islamic Republic of": "Iran",
	"Bolivia, Plurinational State of": "Bolivia", "Venezuela, Bolivarian Republic of": "Venezuela",
	"Tanzania, United Republic of": "Tanzania", "Macedonia": "North Macedonia",
	"Swaziland": "eSwatini", "Eswatini": "eSwatini", "Burma": "Myanmar", "Holland": "Netherlands",
	"Türkiye": "Turkey", "Turkiye": "Turkey", "DR Congo": "Dem. Rep. Congo", "DRC": "Dem. Rep. Congo",
	"Democratic Republic of the Congo": "Dem. Rep. Congo", "Congo, The Democratic Republic of the": "Dem. Rep. Congo",
	"Republic of the Congo": "Congo", "Moldova, Republic of": "Moldova", "Taiwan, Province of China": "Taiwan",
	"Hong Kong SAR": "Hong Kong", "Macao": "Macao", "Macau": "Macao", "Brunei Darussalam": "Brunei",
	"Cape Verde": "Cabo Verde", "East Timor": "Timor-Leste", "Palestine, State of": "Palestine",
	"Vatican": "Vatican", "Holy See": "Vatican", "UAE": "United Arab Emirates",
	"Bosnia and Herzegovina": "Bosnia and Herz.", "Dominican Republic": "Dominican Rep.",
	"Central African Republic": "Central African Rep.", "South Sudan": "S. Sudan",
	"Equatorial Guinea": "Eq. Guinea", "Solomon Islands": "Solomon Is.",
}

// countryKey folds a name the ways people write it differently: case,
// accents, and the punctuation and spacing between words.
func countryKey(s string) string {
	var b strings.Builder
	for _, r := range unorm.NFD.String(s) {
		switch {
		case unicode.Is(unicode.Mn, r):
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(unicode.ToLower(r))
		}
	}
	return b.String()
}

// countryOutline is the name and GeoJSON outline of the country v names, and
// false when the atlas has none by that name or code.
func countryOutline(v string) (name, outline string, ok bool) {
	by, err := atlas()
	if err != nil {
		return "", "", false
	}
	c, ok := by[countryKey(v)]
	if !ok {
		return "", "", false
	}
	return c.Name, string(c.Geometry), true
}

/*
landAround is the outlines of the countries the data does not name that reach
into box: the rest of the map, drawn unshaded under the shaded ones so a
handful of countries are read where they are rather than floating on paper.
Only those in view, because the whole world is most of a megabyte of path.
*/
func landAround(drawn map[string]int, box Bounds, tolerance float64) []string {
	by, err := atlas()
	if err != nil {
		return nil
	}
	seen := map[*country]bool{}
	var out []string
	for _, c := range by {
		if seen[c] {
			continue
		}
		seen[c] = true
		if _, ok := drawn[c.Name]; ok {
			continue
		}
		own := newBounds()
		path, _, err := geoPath(string(c.Geometry), tolerance, own)
		if err != nil || !overlaps(*own, box) {
			continue
		}
		out = append(out, path)
	}
	slices.Sort(out)
	return out
}

func overlaps(a, b Bounds) bool {
	return a.MinX <= b.MaxX && b.MinX <= a.MaxX && a.MinY <= b.MaxY && b.MinY <= a.MaxY
}
