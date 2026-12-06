// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Moving moves a project's reports from one datasource to another.

package api

import (
	"context"

	"github.com/gsoultan/cronos/internal/app/move"
	"github.com/gsoultan/cronos/internal/core/principal"
	"github.com/gsoultan/cronos/internal/core/tables"
)

// Moving moves a project's reports from one datasource to another, a step at
// a time; see package move.
type Moving interface {
	Plan(ctx context.Context, pr principal.Principal, from, to string) (move.Plan, error)
	Copy(ctx context.Context, pr principal.Principal, from, to, table, target string, tu tables.Tuning) (move.Copied, error)
	Compare(ctx context.Context, pr principal.Principal, from, to, report string, finals []string) (move.ReportCheck, error)
	Move(ctx context.Context, pr principal.Principal, from, to string, edits []move.Edit, finals []string) ([]move.Moved, error)
	Undo(ctx context.Context, pr principal.Principal, moved []move.Moved) ([]move.Moved, error)
}
