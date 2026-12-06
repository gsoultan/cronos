// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Connections finds a datasource's open connection.

package tablecopy

import "database/sql"

// Connections finds a datasource's open connection by name: the registry a
// project's reports already read through.
type Connections interface {
	DB(name string) (*sql.DB, bool)
}
