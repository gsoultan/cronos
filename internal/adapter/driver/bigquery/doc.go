// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Package documentation for bigquery.

/*
Package bigquery is a read-only database/sql driver over Google's own BigQuery
client, registered as cronos-bigquery.

Google publishes no database/sql driver, and the third-party ones load their
credentials from wherever a DSN points, a local file or a URL included. A
datasource's DSN is written by whoever may publish one, so this driver takes a
service account key inline, from a secret, or the process's own Application
Default Credentials, and nothing else:

	bigquery://project/dataset?location=EU&maximumBytesBilled=10000000000&credentials=${secret:bq-key}

The key is the service account's JSON, base64-encoded so it survives a URL.
maximumBytesBilled is the cap BigQuery enforces on each query; one that would
scan more fails rather than billing. Each `?` in a statement is sent as a
positional query parameter. A value written as a date, 2026-07-01, is sent as a
DATE, because BigQuery compares a DATE column with a STRING parameter not at
all; compare it with a DATE column, or cast in the dataset's query.
*/
package bigquery
