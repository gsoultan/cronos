// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Package advice turns what report queries cost, and how their databases ran
// them, into recommendations.

/*
Package advice turns what report queries cost, and how their databases ran
them, into recommendations.

Deterministic and pure: the same timings and plans give the same advice, every
recommendation carries the checks that led to it — the ones that ruled other
causes out included — and the SQL it proposes is written here, never by a
model. Nothing in it reads a database or the clock.
*/
package advice
