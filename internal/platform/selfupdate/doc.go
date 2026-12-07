// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Puts a verified release beside the running binary and starts it.

/*
Package selfupdate is the part of an in-app update that touches the operating
system: where a new binary is kept, how the process becomes it, and how it
goes back.

A package install cannot write /usr/bin — the unit runs with
ProtectSystem=strict, and should — so a release is staged under the state
directory instead, /var/lib/cronos/releases/v2.2.0/cronosd, and a file named
current says which one to run. Launch, the first thing cronosd does, execs
the staged binary when current names one newer than itself. The process keeps
its PID, its unit and its environment; systemd sees a long-running service
that happened to exec.

Going back is the same move the other way. A new build that fails to start
before it has changed the schema marks itself failed, clears current and
execs the binary it came from, which starts as if nothing happened and says
what did. Once the schema has changed there is no going back by restart —
the older build refuses a newer schema — and the new build stays, failing
loudly, for somebody to restore the backup taken before it.

A newer package wins over an older staged release: apt upgrading past what
the console installed clears current rather than being overridden by it.
*/
package selfupdate
