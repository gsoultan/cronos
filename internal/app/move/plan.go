// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Plan is everything a move would do, proposed and not yet done.

package move

import "github.com/gsoultan/cronos/internal/core/translate"

// Plan is everything a move would do, proposed and not yet done: for a
// person to read, change where they disagree, and then carry out a step at a
// time.
type Plan struct {
	From         string             `json:"from"`
	To           string             `json:"to"`
	FromDatabase translate.Database `json:"fromDatabase"`
	ToDatabase   translate.Database `json:"toDatabase"`
	Datasets     []DatasetPlan      `json:"datasets"`
	Tables       []TablePlan        `json:"tables"`
	// Reports are every report that reads a dataset the move changes.
	Reports []string `json:"reports"`
}
