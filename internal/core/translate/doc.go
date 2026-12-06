// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Package translate rewrites a dataset's SQL from one database's dialect to
// another's.

/*
Package translate rewrites a dataset's SQL from one database's dialect to
another's, so a report can move to a source of a different vendor and stay the
same report.

It is a rewriter, not a compiler. The statement is cut into tokens and
parenthesised groups, and a closed set of rules each replaces one construct
the two databases spell differently: quoting, casts, concatenation, date
truncation, intervals, row caps, and the functions that have a direct
equivalent. Everything it does not recognise passes through byte for byte —
comments, spacing and the `{{ .params.x }}` holes included — because the
author's statement is the artifact, and our rendering of it is not.

What has no faithful equivalent is not approximated silently. It is rewritten
to the nearest thing and returned as a Note on its line, or left alone with a
Note saying why. A translation is a proposal a person reviews and a comparison
run proves; it is never published on its own say-so.
*/
package translate
