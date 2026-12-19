// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Package documentation for snowflake.

/*
Package snowflake registers Snowflake's own Go driver under the name cronos
opens a Snowflake source with.

The DSN is the driver's own: user:password@account/database/schema?warehouse=…
&role=…. A password belongs in a secret, as ${secret:name}, like any other.
*/
package snowflake
