// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Moved rewrites a dataset document to read another datasource, leaving the
// rest of it as its author wrote it.

package yaml

import (
	"bytes"
	"fmt"

	"github.com/gsoultan/cronos/internal/core/definition"
	"gopkg.in/yaml.v3"
)

/*
Moved is raw — a dataset document — reading to where it read from, with its
query and its row-level security predicates replaced by ds's.

Not Encoder, for the reason Reconnected is not: the document is the author's,
and a move changes where it reads and how its SQL is spelled, not their
comments, their field order or anything else they wrote. A predicate is
replaced by position; a dataset whose list of predicates does not line up
with ds's is refused rather than half-moved.
*/
func Moved(raw []byte, from, to string, ds definition.Dataset) ([]byte, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrDecode, err)
	}
	spec := child(root(&doc), "spec")
	if spec == nil {
		return nil, fmt.Errorf("%w: a dataset with no spec", ErrDecode)
	}
	if err := resource(spec, from, to); err != nil {
		return nil, err
	}
	if q := child(spec, "query"); q != nil && q.Kind == yaml.ScalarNode {
		q.Value, q.Tag, q.Style = ds.Query, "!!str", yaml.LiteralStyle
	}
	if err := predicates(spec, ds.RowLevelSecurity); err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(Indent)
	if err := enc.Encode(&doc); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrEncode, err)
	}
	if err := enc.Close(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrEncode, err)
	}
	return buf.Bytes(), nil
}

// resource points every source reference naming from at to.
func resource(spec *yaml.Node, from, to string) error {
	sources := child(spec, "sources")
	if sources == nil || sources.Kind != yaml.SequenceNode {
		return fmt.Errorf("%w: a dataset with no sources", ErrDecode)
	}
	found := false
	for _, s := range sources.Content {
		if ref := child(s, "ref"); ref != nil && ref.Value == from {
			ref.Value, ref.Tag, ref.Style = to, "!!str", 0
			found = true
		}
	}
	if !found {
		return fmt.Errorf("%w: the dataset does not read %q", ErrDecode, from)
	}
	return nil
}

func predicates(spec *yaml.Node, scopes []definition.RowScope) error {
	list := child(spec, "rowLevelSecurity")
	if list == nil {
		if len(scopes) > 0 {
			return fmt.Errorf("%w: row-level security the document does not have", ErrDecode)
		}
		return nil
	}
	if list.Kind != yaml.SequenceNode || len(list.Content) != len(scopes) {
		return fmt.Errorf("%w: the dataset's row-level security changed while it was moved", ErrDecode)
	}
	for i, item := range list.Content {
		if p := child(item, "predicate"); p != nil && p.Kind == yaml.ScalarNode {
			p.Value, p.Tag = scopes[i].Predicate, "!!str"
		}
	}
	return nil
}
