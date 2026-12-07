// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Version is a release number that orders the way people read it.

package release

import (
	"fmt"
	"strconv"
	"strings"
)

/*
Version is major.minor.patch with an optional pre-release suffix.

Compared as numbers, never as text: as strings "2.10.0" sorts before "2.9.0",
and an updater that believed that would offer a downgrade as an upgrade. A
build that is not a tagged release — a commit hash, "unknown" — does not parse,
and the updater treats that as "no idea where this is", which is a reason to
offer nothing rather than everything.
*/
type Version struct {
	Major, Minor, Patch int
	// Pre is the part after a hyphen: "rc.1" in 2.1.0-rc.1. A version with
	// one is older than the same numbers without.
	Pre string
}

// Step is how far apart two versions are.
type Step string

// The steps, from smallest.
const (
	Same  Step = "same"
	Patch Step = "patch"
	Minor Step = "minor"
	Major Step = "major"
	Older Step = "older"
)

// Parse reads "v2.1.0", "2.1.0" or "2.1.0-rc.1".
func Parse(s string) (Version, error) {
	raw := strings.TrimPrefix(strings.TrimSpace(s), "v")
	core, pre, _ := strings.Cut(raw, "-")
	// Build metadata is not part of a version's order, and goreleaser never
	// writes it; refusing it is simpler than pretending to rank it.
	if strings.Contains(core, "+") {
		return Version{}, fmt.Errorf("release: %q carries build metadata", s)
	}
	parts := strings.Split(core, ".")
	if len(parts) != 3 {
		return Version{}, fmt.Errorf("release: %q is not major.minor.patch", s)
	}
	var n [3]int
	for i, p := range parts {
		v, err := strconv.Atoi(p)
		if err != nil || v < 0 || (len(p) > 1 && p[0] == '0') {
			return Version{}, fmt.Errorf("release: %q is not major.minor.patch", s)
		}
		n[i] = v
	}
	return Version{Major: n[0], Minor: n[1], Patch: n[2], Pre: pre}, nil
}

// String is the version as it is tagged, with the v.
func (v Version) String() string {
	s := fmt.Sprintf("v%d.%d.%d", v.Major, v.Minor, v.Patch)
	if v.Pre != "" {
		s += "-" + v.Pre
	}
	return s
}

// Compare is negative when v is older than o, zero when equal, positive when
// newer.
func (v Version) Compare(o Version) int {
	for _, d := range [3]int{v.Major - o.Major, v.Minor - o.Minor, v.Patch - o.Patch} {
		if d != 0 {
			return d
		}
	}
	switch {
	case v.Pre == o.Pre:
		return 0
	case v.Pre == "":
		return 1
	case o.Pre == "":
		return -1
	}
	return comparePre(v.Pre, o.Pre)
}

// StepTo says how big a move from v to next is.
func (v Version) StepTo(next Version) Step {
	switch c := next.Compare(v); {
	case c < 0:
		return Older
	case c == 0:
		return Same
	case next.Major != v.Major:
		return Major
	case next.Minor != v.Minor:
		return Minor
	}
	return Patch
}

// comparePre orders "rc.2" before "rc.10": dot-separated, numbers as numbers.
func comparePre(a, b string) int {
	as, bs := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(as) && i < len(bs); i++ {
		x, xerr := strconv.Atoi(as[i])
		y, yerr := strconv.Atoi(bs[i])
		switch {
		case xerr == nil && yerr == nil && x != y:
			return x - y
		case xerr != nil || yerr != nil:
			if c := strings.Compare(as[i], bs[i]); c != 0 {
				return c
			}
		}
	}
	return len(as) - len(bs)
}

// MarshalText writes the version as it is tagged, so JSON carries "v2.2.0".
func (v Version) MarshalText() ([]byte, error) { return []byte(v.String()), nil }

// UnmarshalText reads it back.
func (v *Version) UnmarshalText(b []byte) error {
	p, err := Parse(string(b))
	if err != nil {
		return err
	}
	*v = p
	return nil
}
