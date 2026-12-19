// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for a report's own series colours in the template.

package paginated

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// seriesColors stages doc and asks the template, through Typst, what its
// first three series colours came out as.
func seriesColors(t *testing.T, colors []string) []string {
	t.Helper()
	doc := fixture(1)
	doc.Colors = colors
	dir := t.TempDir()
	if err := New(TypstCLI{}).stage(dir, doc); err != nil {
		t.Fatal(err)
	}
	probe := `#import "main.typ": palette
#metadata(range(1, 4).map(i => palette.at("series-" + str(i)).to-hex())) <probe>`
	if err := os.WriteFile(filepath.Join(dir, "probe.typ"), []byte(probe), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(TypstCLI{}.bin(), "query", "--root", dir, "probe.typ", "<probe>", "--field", "value", "--one")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("typst query: %v: %s", err, stderrOf(err))
	}
	var got []string
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("typst query returned %q: %v", out, err)
	}
	return got
}

func TestAReportsColorsReplaceTheSeriesColours(t *testing.T) {
	got := seriesColors(t, []string{"#0B6E4F", "#f2a541"})
	want := []string{"#0b6e4f", "#f2a541", "#1baf7a"}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("series-%d = %s, want %s (all: %v)", i+1, got[i], want[i], got)
		}
	}
}

func TestAReportWithoutColorsKeepsTheHouseSeriesColours(t *testing.T) {
	got := seriesColors(t, nil)
	if got[0] != "#2a78d6" || got[1] != "#eb6834" {
		t.Errorf("series colours = %v, want the house palette", got)
	}
}
