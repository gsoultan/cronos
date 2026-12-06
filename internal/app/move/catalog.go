// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Catalog is what a project defines.

package move

import "github.com/gsoultan/cronos/internal/core/definition"

// Catalog is what a project defines: the running view of its definitions.
type Catalog interface {
	DataSources() []definition.DataSource
	Datasets() []definition.Dataset
	Reports() []definition.Report
}
