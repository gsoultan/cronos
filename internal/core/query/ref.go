// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// ref is one {{ .source.name }} hole in a template.

package query

// ref is one {{ .source.name }} hole in a template.
//
// Two sources and no more. A hole that named anything else would be a way to
// reach values the caller was never given — the parser rejects them rather
// than resolving to empty, because a silent empty in a predicate is a
// predicate that stopped restricting.
type ref struct {
	source string // "params" or "scope"
	name   string
}

const (
	fromParams = "params"
	fromScope  = "scope"
)
