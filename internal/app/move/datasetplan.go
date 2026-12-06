// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// DatasetPlan is one dataset's part of a move.

package move

import "github.com/gsoultan/cronos/internal/core/translate"

// DatasetPlan is one dataset's part of a move: its SQL as the target will
// read it, and what in it a person should check.
type DatasetPlan struct {
	Name  string `json:"name"`
	Title string `json:"title,omitempty"`
	// Version is the stored version planned from. Move refuses to replace a
	// dataset somebody changed since.
	Version string   `json:"version,omitempty"`
	Reports []string `json:"reports"`
	// Original is the query as it reads now, for the review page to set
	// beside its translation.
	Original string `json:"original"`
	// Query and RowScopes are the dataset's SQL and its row-level security
	// predicates, translated.
	Query     translate.Translation   `json:"query"`
	RowScopes []translate.Translation `json:"rowScopes,omitempty"`
	// Tables are the target's names for the tables it reads.
	Tables []string `json:"tables"`
	// Problem says why this dataset cannot be moved as planned. Set, Move
	// refuses it.
	Problem string `json:"problem,omitempty"`
}
