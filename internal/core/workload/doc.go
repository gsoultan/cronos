// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Package documentation for workload.

// Package workload is what the queries behind reports cost.
//
// One record per query a report ran, never per row it returned: which source
// answered, the statement's shape with every literal taken out, how long the
// reader waited and how many rows came back. Rolled up by the hour, because
// the questions asked of it — what is slow, how often, for whom, getting
// worse — are about patterns, and a row per execution kept for a month on a
// busy deployment is a table bigger than the reports it describes.
//
// It holds no data. A statement is stored as its fingerprinted shape, so
// "WHERE region = 'EMEA'" and "WHERE region = 'APAC'" are one entry and
// neither value is kept. That is what lets the performance pages show a
// query to an organization's administrator without showing them a row of it.
//
// Everything is keyed by organization and project. A platform administrator
// has no reading of it, for the same reason they have none of a report.
package workload
