// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// What a cronos release is, and which ones a deployment may move to.

/*
Package release says what a published version of cronos is and decides which
one a running deployment may move to.

Nothing here downloads or installs anything. It is the vocabulary the update
use case and its adapters share: a version that orders correctly (2.10.0 is
newer than 2.9.0, and 2.1.0-rc.1 older than 2.1.0), a release with its assets,
and the policy an Owner sets for which releases install without being asked.
*/
package release
