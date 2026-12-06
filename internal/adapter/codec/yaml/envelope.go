// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// envelope is the outer document, common to every kind.

package yaml

import "gopkg.in/yaml.v3"

// envelope is the outer document, common to every kind.
//
// Spec is held unparsed until the kind is known, so a Dataset's fields are
// never decoded against a Report's shape — which would silently drop
// everything rather than say the kind was wrong.
type envelope struct {
	APIVersion string    `yaml:"apiVersion"`
	Kind       string    `yaml:"kind"`
	Metadata   metadata  `yaml:"metadata"`
	Spec       yaml.Node `yaml:"spec"`
}

// metadata is a definition's identity, which lives outside the spec because it
// is what the repository indexes rather than what the engine executes.
//
// omitempty is for Encoder, which shares this type: a definition with no folder
// should not write `folder: ""`, both because it is noise in a file someone
// reviews and because an empty string is a claim where absence is the truth.
// It has no effect on decoding, where an absent key already means the zero
// value.
type metadata struct {
	Name string `yaml:"name"`
	// Title is what a person calls it, where the name is the identifier other
	// definitions point at. Every kind has one: an author who typed a name
	// into a form and had it silently discarded on save would find the field
	// blank the next time they opened it.
	Title       string            `yaml:"title,omitempty"`
	Description string            `yaml:"description,omitempty"`
	Folder      string            `yaml:"folder,omitempty"`
	Labels      map[string]string `yaml:"labels,omitempty"`
}
