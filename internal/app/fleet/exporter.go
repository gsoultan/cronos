// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Exporter is what a snapshot is read from.

package fleet

import (
	"context"

	"github.com/gsoultan/cronos/internal/app/vault"
	"github.com/gsoultan/cronos/internal/core/worker"
)

// Exporter reads one organization's served projects, and their sealed secrets.
type Exporter interface {
	Export(ctx context.Context, org string, projects []string) (map[string][]worker.Row, []vault.Stored, error)
}
