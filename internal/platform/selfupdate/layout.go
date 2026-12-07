// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Layout is where staged releases and the pointer to the current one live.

package selfupdate

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Layout is the releases directory under the state directory.
type Layout struct {
	Dir string
}

// In is the layout under a state directory.
func In(state string) Layout { return Layout{Dir: filepath.Join(state, "releases")} }

// Binary is where a staged release's binary is.
func (l Layout) Binary(version, name string) string {
	return filepath.Join(l.Dir, version, name)
}

// Current is the version current names, or "".
func (l Layout) Current() string {
	b, err := os.ReadFile(filepath.Join(l.Dir, "current"))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

// SetCurrent points at a staged version, atomically.
func (l Layout) SetCurrent(version string) error {
	return writeAtomic(filepath.Join(l.Dir, "current"), []byte(version+"\n"))
}

// ClearCurrent stops pointing anywhere: the packaged binary runs.
func (l Layout) ClearCurrent() error {
	err := os.Remove(filepath.Join(l.Dir, "current"))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

// MarkFailed records why a version could not start, so Launch never runs it
// again by itself.
func (l Layout) MarkFailed(version, reason string) error {
	return writeAtomic(filepath.Join(l.Dir, version, "failed"), []byte(reason))
}

// Failed says whether a version was marked failed, and why.
func (l Layout) Failed(version string) (string, bool) {
	b, err := os.ReadFile(filepath.Join(l.Dir, version, "failed"))
	return string(b), err == nil
}

// Attempt counts one more start of a version, and returns the count.
func (l Layout) Attempt(version string) int {
	path := filepath.Join(l.Dir, version, "attempts")
	b, _ := os.ReadFile(path)
	n, _ := strconv.Atoi(strings.TrimSpace(string(b)))
	n++
	_ = writeAtomic(path, []byte(strconv.Itoa(n)))
	return n
}

// MarkGood records that a version stayed up through its probation.
func (l Layout) MarkGood(version string) error {
	return writeAtomic(filepath.Join(l.Dir, version, "good"), nil)
}

// Good says whether it did.
func (l Layout) Good(version string) bool {
	_, err := os.Stat(filepath.Join(l.Dir, version, "good"))
	return err == nil
}

// Forget clears a failure and its count, for "Try again".
func (l Layout) Forget(version string) {
	_ = os.Remove(filepath.Join(l.Dir, version, "failed"))
	_ = os.Remove(filepath.Join(l.Dir, version, "attempts"))
}

func writeAtomic(path string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
