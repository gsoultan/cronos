// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Package documentation for workerd.

/*
Package workerd runs a worker: it dials the platform, keeps a copy of each
organization it serves, runs one cronosd per organization, and answers viewers
at each project's address by passing the request to that organization's
process.

One process per organization is the isolation a shared worker promises. Impack
and Mulford never share memory, a connection pool, a secrets key or a signing
key: each organization has its own store file and its own keys under the
worker's directory, and its own operating-system process reading them. The
front door routes by the request's host and by nothing a viewer sends, so a
request to dashboard.mulford.id cannot reach Impack's process at all.
*/
package workerd
