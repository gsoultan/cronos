// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Package documentation for synology.

/*
Package synology reads a Synology Office spreadsheet, one of two ways.

Through Synology Drive (Drive), the default: cronos signs in to DSM as an
ordinary account and asks Drive to export the spreadsheet as .xlsx — what
Drive's own Download does — then reads the workbook. Nothing to install on
the NAS beyond Synology Office. The calls are DSM's web API, which Synology
documents for its other packages but not for this export; they are the ones
Drive's page makes.

Through Synology's Spreadsheet API (Client), for those who run it: Synology
ships it as a container (synology/spreadsheet-api) beside Synology Office; it
signs in to DSM itself and answers for the spreadsheets that account can open.
A read is two requests per tab — the sheets and their sizes, then each sheet's
cells with their formats, the styles endpoint rather than the values one,
because only the format says that 46000 is the sixth of December. The token
lives 28 days and dies with the DSM session, so a 401 signs in again once
before it is believed.

Which one a source uses is in its sealed credentials: an api address means the
container, none means Drive. Open chooses.
*/
package synology
