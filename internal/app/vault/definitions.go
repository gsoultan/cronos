// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Definitions are the running view of a project, read to say which secrets it
// uses and to find the datasources a changed one belongs to.

package vault

import "github.com/gsoultan/cronos/internal/core/definition"

// Definitions are the running view of a project, read to say which secrets it
// uses and to find the datasources a changed one belongs to.
type Definitions interface {
	DataSources() []definition.DataSource
	Reports() []definition.Report
}
