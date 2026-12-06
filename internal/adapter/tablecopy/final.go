// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Reads a ClickHouse table that merges rows as of its latest merge.

package tablecopy

import (
	"context"
	"strings"

	"github.com/gsoultan/cronos/internal/core/translate"
)

// final is " FINAL" when from is a ClickHouse table whose engine merges rows
// — a ReplacingMergeTree and its kin — so a copy reads each key once, as the
// reports did, and not every version still waiting to be merged away.
func final(ctx context.Context, from Side) (string, error) {
	if from.Database != translate.ClickHouse {
		return "", nil
	}
	schema, name := split(from.Table)
	var engine string
	err := from.DB.QueryRowContext(ctx, "SELECT engine FROM system.tables WHERE name = ? AND database = if(? = '', currentDatabase(), ?)",
		name, schema, schema).Scan(&engine)
	if err != nil {
		return "", err
	}
	for _, merging := range []string{"Replacing", "Collapsing", "Aggregating", "Summing"} {
		if strings.Contains(engine, merging) {
			return " FINAL", nil
		}
	}
	return "", nil
}
