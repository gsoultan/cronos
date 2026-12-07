// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests that versions order as numbers and policies install what they say.

package release

import (
	"testing"
	"time"
)

func TestVersionsOrderAsNumbersNotText(t *testing.T) {
	order := []string{"v1.2.4", "v2.0.0-rc.1", "v2.0.0-rc.2", "v2.0.0-rc.10", "v2.0.0", "v2.9.0", "v2.10.0"}
	for i := 1; i < len(order); i++ {
		a, _ := Parse(order[i-1])
		b, err := Parse(order[i])
		if err != nil {
			t.Fatal(err)
		}
		if a.Compare(b) >= 0 || b.Compare(a) <= 0 {
			t.Errorf("%s should be older than %s", a, b)
		}
	}
}

func TestABuildThatIsNotATagDoesNotParse(t *testing.T) {
	for _, s := range []string{"unknown", "4f51af4e9c1d", "4f51af4e9c1d+dirty", "2.1", "2.01.0", "2.1.0+meta"} {
		if _, err := Parse(s); err == nil {
			t.Errorf("%q parsed", s)
		}
	}
}

func TestStepsBetweenVersions(t *testing.T) {
	v := func(s string) Version { x, _ := Parse(s); return x }
	cases := map[[2]string]Step{
		{"2.1.0", "2.1.2"}: Patch, {"2.1.0", "2.2.0"}: Minor, {"2.1.0", "3.0.0"}: Major,
		{"2.1.0", "2.1.0"}: Same, {"2.1.0", "2.0.9"}: Older,
	}
	for in, want := range cases {
		if got := v(in[0]).StepTo(v(in[1])); got != want {
			t.Errorf("%s → %s: %s, want %s", in[0], in[1], got, want)
		}
	}
}

func TestThePolicyInstallsOnlyWhatItSays(t *testing.T) {
	v := func(s string) Version { x, _ := Parse(s); return x }
	run := v("2.1.0")
	patches := Policy{Mode: Patches, From: 2, Hours: 2, Zone: "UTC"}
	if !patches.Installs(run, v("2.1.1")) || patches.Installs(run, v("2.2.0")) ||
		patches.Installs(run, v("2.1.1-rc.1")) || patches.Installs(run, v("2.0.9")) {
		t.Error("patches installs more or less than bug fixes")
	}
	if (Policy{Mode: Manual}).Installs(run, v("2.1.1")) {
		t.Error("manual installed something")
	}
	if !(Policy{Mode: Every}).Installs(run, v("3.0.0")) {
		t.Error("every refused a newer release")
	}
}

func TestTheWindowWrapsPastMidnight(t *testing.T) {
	p := Policy{Mode: Patches, From: 23, Hours: 3, Zone: "UTC"}
	at := func(h int) time.Time { return time.Date(2026, 12, 7, h, 30, 0, 0, time.UTC) }
	for h, want := range map[int]bool{22: false, 23: true, 0: true, 1: true, 2: false} {
		if p.Open(at(h)) != want {
			t.Errorf("%02d:30 open=%v", h, !want)
		}
	}
	if (Policy{Mode: Patches, From: 2, Hours: 2, Zone: "Mars/Olympus"}).Check() == nil {
		t.Error("an unknown zone was accepted")
	}
}
