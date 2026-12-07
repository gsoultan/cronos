// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Policy is which releases install themselves, and when.

package release

import (
	"fmt"
	"time"
)

// Modes for automatic installation. Checking and telling happen in every one.
const (
	// Manual installs nothing without somebody pressing Update.
	Manual = "manual"
	// Patches installs bug-fix releases of the running minor version.
	Patches = "patches"
	// Every installs every newer release.
	Every = "every"
)

/*
Policy is what the Owner chose on the Updates page.

The default installs bug-fix releases inside a quiet window and asks about the
rest: a patch release of cronos only ever adds tables and fixes, and the thing
an unattended server most needs is the security fix it would otherwise wait a
month for. A minor or major release changes what people see, and somebody
should decide when that happens.
*/
type Policy struct {
	Mode string `json:"mode"`
	// From is the hour, local to Zone, the window opens; Hours how long it
	// stays open.
	From  int    `json:"from"`
	Hours int    `json:"hours"`
	Zone  string `json:"zone"`
}

// Default is the policy of a deployment nobody has configured.
func Default() Policy {
	return Policy{Mode: Patches, From: 2, Hours: 2, Zone: "UTC"}
}

// Check refuses a policy that cannot be followed.
func (p Policy) Check() error {
	switch p.Mode {
	case Manual, Patches, Every:
	default:
		return fmt.Errorf("release: mode %q is not manual, patches or every", p.Mode)
	}
	if p.From < 0 || p.From > 23 || p.Hours < 1 || p.Hours > 24 {
		return fmt.Errorf("release: a window opens at an hour 0–23 and lasts 1–24 hours")
	}
	if _, err := time.LoadLocation(p.Zone); err != nil {
		return fmt.Errorf("release: unknown time zone %q", p.Zone)
	}
	return nil
}

// Installs says whether the policy installs a move from running to next by
// itself.
func (p Policy) Installs(running, next Version) bool {
	switch step := running.StepTo(next); {
	case step == Same || step == Older:
		return false
	case p.Mode == Every:
		return true
	case p.Mode == Patches:
		return step == Patch && next.Pre == ""
	}
	return false
}

// Open says whether the window is open at t.
func (p Policy) Open(t time.Time) bool {
	loc, err := time.LoadLocation(p.Zone)
	if err != nil {
		return false
	}
	h := t.In(loc).Hour()
	since := (h - p.From + 24) % 24
	return since < p.Hours
}
