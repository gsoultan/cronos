// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Package documentation for synology.

/*
Package synology reads a Synology Office spreadsheet through Synology's
Spreadsheet API.

The API is not part of DSM. Synology ships it as a container
(synology/spreadsheet-api) that a NAS owner runs beside Synology Office; it
signs in to DSM as an ordinary account and answers for the spreadsheets that
account can open. cronos talks to that container and never to DSM itself.

A read is two requests per tab: the spreadsheet's sheets and their sizes,
then each sheet's cells with their formats — the styles endpoint rather than
the values one, because only the format says that 46000 is the sixth of
December. The sign-in token lives 28 days and dies with the DSM session, so a
401 signs in again once before it is believed.
*/
package synology
