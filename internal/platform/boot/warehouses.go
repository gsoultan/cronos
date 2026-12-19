// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Registers the BigQuery and Snowflake drivers unless built with nowarehouse.

//go:build !nowarehouse

package boot

/*
The two warehouse drivers, in their own file so a build can leave them out.

Google's BigQuery client and gosnowflake bring the cloud SDKs with them, and
together they take the stripped cronosd from about 27MB to about 75MB. A
deployment that reads only its own Postgres or MySQL pays that for nothing, so
`go build -tags nowarehouse` drops this file: such a binary still accepts a
bigquery or snowflake datasource definition, and refuses it at connect time
with the database/sql "unknown driver" error, which names the driver.
*/
import (
	_ "github.com/gsoultan/cronos/internal/adapter/driver/bigquery"
	_ "github.com/gsoultan/cronos/internal/adapter/driver/snowflake"
)
