// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Applier is what this server can do to its own binary.

package update

import "context"

/*
Applier stages a release for this server and restarts into it.

Implemented by the platform (internal/platform/selfupdate), because it is the
operating system's business: where a binary may be written, how a process
becomes another one. Self is this server, as its heartbeat says.
*/
type Applier interface {
	Self() Instance
	// Archive names this server's archive in a release, and the binary in it.
	Archive(version string) (archive, binary string)
	Stage(ctx context.Context, version, archive string, data, sums []byte) error
	// Restart drains and becomes the staged release. It returns at once; the
	// process ends a moment later.
	Restart(backup string)
}
