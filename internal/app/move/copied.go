// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Copied is one table copied into the target.

package move

// Copied is one table copied into the target.
type Copied struct {
	Table   string `json:"table"`
	Created bool   `json:"created"`
	Rows    int64  `json:"rows"`
}
