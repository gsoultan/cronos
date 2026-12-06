// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Translated is a dataset's SQL, spelled for another database.

package move

import (
	"fmt"

	"github.com/gsoultan/cronos/internal/core/definition"
	"github.com/gsoultan/cronos/internal/core/translate"
)

// Translated is a dataset's query and row-level security predicates,
// translated.
type Translated struct {
	Query     translate.Translation
	RowScopes []translate.Translation
}

// Translate spells ds's SQL for to, reading the tables in finals with FINAL.
func Translate(ds definition.Dataset, from, to translate.Database, finals []string) (Translated, error) {
	opts := translate.Options{Final: finals}
	q, err := translate.TranslateWith(ds.Query, from, to, opts)
	if err != nil {
		return Translated{}, fmt.Errorf("the query: %w", err)
	}
	out := Translated{Query: q}
	for i, scope := range ds.RowLevelSecurity {
		p, err := translate.TranslateWith(scope.Predicate, from, to, opts)
		if err != nil {
			return Translated{}, fmt.Errorf("row-level security %d: %w", i+1, err)
		}
		out.RowScopes = append(out.RowScopes, p)
	}
	return out, nil
}
