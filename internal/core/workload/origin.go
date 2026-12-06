// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Origin is what asked for a query: a reader, a host page, a schedule, an editor.

package workload

// Origin is what asked for a query.
//
// Kept because the same query costs different things depending on who waits:
// a portal reader waits on every second of it, a 06:00 burst only on its
// share of the pool. A recommendation that ignored which is which would rank
// a slow nightly export above a dashboard a hundred people open.
type Origin string

const (
	// Portal is somebody reading a report in the portal.
	Portal Origin = "portal"
	// Embed is a host application's page showing a report.
	Embed Origin = "embed"
	// Schedule is a scheduled run or a send.
	Schedule Origin = "schedule"
	// Editor is an author previewing or validating a definition.
	Editor Origin = "editor"
	// Unknown is a query nothing labelled. Kept rather than dropped, so a
	// path that forgot to say where it came from still shows up.
	Unknown Origin = "unknown"
)
