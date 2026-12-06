// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Side is one end of a copy: a database and the table there.

package tablecopy

import (
	"database/sql"

	"github.com/gsoultan/cronos/internal/core/translate"
)

// Side is one end of a copy: the connection, which database it speaks, and
// the table — schema.name or a bare name — read or written.
type Side struct {
	DB       *sql.DB
	Database translate.Database
	Table    string
}
