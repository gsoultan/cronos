// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Test access to the reader's budget.

package xlsx

// ReadWithin reads with a smaller budget than MaxUnpacked, so a test of the
// limit need not build half a gigabyte.
var ReadWithin = read
