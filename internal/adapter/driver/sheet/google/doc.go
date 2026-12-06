// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Package documentation for google.

/*
Package google reads a Google Sheets spreadsheet's tabs, as a service account.

A service account rather than a person's sign-in: a report runs at six in the
morning with nobody there to consent, and a person's token stops working the
day they leave. Somebody shares the spreadsheet with the account's address, as
they would with a colleague, and that share is the whole of what it can read.

The key is the JSON Google's console downloads, sealed like every other
datasource credential. It signs a short assertion that is exchanged for an
hour's access token (RFC 7523); the key itself never leaves this process. The
scope asked for is spreadsheets.readonly, so a key that leaked through cronos
could not be used to change a sheet.

Only net/http and the standard library's RSA: the Google client libraries
would be a module graph larger than everything else cronos reads databases with,
for two requests.
*/
package google
