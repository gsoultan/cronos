// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Reconnected rewrites a datasource document's connection, leaving the rest of
// it untouched.

package yaml

import (
	"bytes"
	"fmt"

	"github.com/gsoultan/cronos/internal/core/definition"
	"gopkg.in/yaml.v3"
)

/*
Reconnected is raw with its connection — spec.dsn and spec.credentials — set to
what src says, and nothing else changed.

For a datasource whose credentials were lifted into the vault. Not Encoder:
the document an author submitted is the artifact (see publish.Store), so its
comments, its order and every other field stay as they wrote them; only the
two strings that held a password are replaced. A key the document did not have
is not added, and a key src empties is left as it was.
*/
func Reconnected(raw []byte, src definition.DataSource) ([]byte, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrDecode, err)
	}
	spec := child(root(&doc), "spec")
	if spec == nil {
		return nil, fmt.Errorf("%w: a datasource with no spec", ErrDecode)
	}
	set(spec, "dsn", src.DSN)
	set(spec, "credentials", src.Credentials)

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

func root(doc *yaml.Node) *yaml.Node {
	if doc.Kind == yaml.DocumentNode && len(doc.Content) == 1 {
		return doc.Content[0]
	}
	return doc
}

// child is the value under key in a mapping, or nil.
func child(node *yaml.Node, key string) *yaml.Node {
	if node.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value == key {
			return node.Content[i+1]
		}
	}
	return nil
}

// set replaces a scalar's value, quoted so a ${…} reads as text.
func set(mapping *yaml.Node, key, value string) {
	v := child(mapping, key)
	if v == nil || v.Kind != yaml.ScalarNode || value == "" || v.Value == value {
		return
	}
	v.Value = value
	v.Tag = "!!str"
	v.Style = yaml.DoubleQuotedStyle
}
