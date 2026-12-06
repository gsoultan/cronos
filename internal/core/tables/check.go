// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Check refuses a tuning that names what the table does not have.

package tables

import (
	"fmt"
	"slices"
)

// methods are the index methods Create writes; anything else would be
// written into DDL as it came.
var methods = []string{"", "brin", "columnstore", "bloom_filter", "minmax"}

// Check refuses a tuning a person changed into one that names a column t
// does not have or an index method Create does not write. Every name is
// quoted anyway; this is so a typo is an error now and not a failed CREATE.
func Check(t Table, tu Tuning) error {
	cols := slices.Concat(tu.Key, tu.Sort, tu.Compact, tu.Order, []string{tu.Partition, tu.Version})
	for _, ix := range tu.Indexes {
		if !slices.Contains(methods, ix.Method) {
			return fmt.Errorf("%w: an index of method %q", ErrUnsupported, ix.Method)
		}
		cols = slices.Concat(cols, ix.Columns, ix.Include)
	}
	for _, c := range cols {
		if _, ok := t.Column(c); c != "" && !ok {
			return fmt.Errorf("%w: %s has no column %q", ErrUnsupported, t.Name, c)
		}
	}
	return nil
}
