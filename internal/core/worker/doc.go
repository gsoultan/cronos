// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Package documentation for worker.

/*
Package worker is what a worker is: a machine outside the platform that serves
one or more projects to the people who view them.

Reports are built and managed on the platform. A worker holds a copy of what
the projects it serves have published, answers viewers at each project's own
address, and runs the queries whose databases only it can reach. It dials out
to the platform and is never dialled, which is why one behind a firewall or a
Cloudflare Tunnel needs no open port.

The rule this package exists to hold: an address belongs to exactly one
project. A shared worker serves several organizations, and the only thing that
keeps one organization's viewers out of another's data is that a request is
answered for the project its address names and no other.
*/
package worker
