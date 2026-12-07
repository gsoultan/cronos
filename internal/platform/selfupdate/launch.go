// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Launch becomes the staged release, and Return goes back from it.

package selfupdate

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/gsoultan/cronos/internal/core/release"
)

// Environment a handover carries.
const (
	// Previous is the binary a new build came from, set by Launch. Its
	// presence is how a build knows it is on probation.
	Previous = "CRONOS_UPDATE_PREVIOUS"
	// Returned is set by Return on the binary it goes back to:
	// "v2.2.0: why".
	Returned = "CRONOS_UPDATE_RETURNED"
)

/*
Launch execs the staged release current names, when it is newer than this
binary and was not marked failed. It returns only when there is nothing to
become, and the caller carries on as itself.

A build that is not a release (a commit hash) never becomes anything: there is
no saying which is newer.
*/
func Launch(l Layout, name, own string) {
	cur := l.Current()
	if cur == "" {
		return
	}
	target, err1 := release.Parse(cur)
	self, err2 := release.Parse(own)
	if err1 != nil || err2 != nil || target.Compare(self) <= 0 {
		// The package caught up with or passed the staged release: it wins.
		if err1 == nil && err2 == nil && target.Compare(self) < 0 {
			_ = l.ClearCurrent()
		}
		return
	}
	if _, failed := l.Failed(cur); failed {
		return
	}
	bin := l.Binary(cur, name)
	if _, err := os.Stat(bin); err != nil {
		return
	}
	// A build that keeps dying after it started — past the point where it
	// could go back by itself — is not launched a fourth time.
	if !l.Good(cur) && l.Attempt(cur) > maxAttempts {
		_ = l.MarkFailed(cur, "it stopped before it had been up long enough, "+fmt.Sprint(maxAttempts)+" times")
		_ = l.ClearCurrent()
		fmt.Fprintf(os.Stderr, "cronosd: %s kept stopping; running %s\n", cur, own)
		return
	}
	self2, _ := os.Executable()
	env := append(without(os.Environ(), Previous, Returned), Previous+"="+self2)
	// Exec only returns on failure; then this binary carries on.
	err := syscall.Exec(bin, append([]string{bin}, os.Args[1:]...), env)
	fmt.Fprintf(os.Stderr, "cronosd: could not start the staged %s (%v); running %s\n", cur, err, own)
}

/*
Return goes back to the binary this one was launched from, after marking this
version failed so it is never launched again by itself. It returns only if it
could not: then the caller exits with its error and systemd starts the packaged
binary, which Launch will not hand over again.
*/
func Return(l Layout, own, reason string) {
	prev := os.Getenv(Previous)
	if prev == "" {
		return
	}
	_ = l.MarkFailed(own, reason)
	// Back to a release staged before this one, it stays current, so the
	// next start runs it again rather than the package under both.
	if v, ok := l.staged(prev); ok {
		_ = l.SetCurrent(v)
	} else {
		_ = l.ClearCurrent()
	}
	env := append(without(os.Environ(), Previous, Returned), Returned+"="+own+": "+reason)
	_ = syscall.Exec(prev, append([]string{prev}, os.Args[1:]...), env)
}

// Relaunch execs this same binary again, with extra environment. Launch, on
// the way in, then hands over to whatever current names.
func Relaunch(extra ...string) error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	env := append(without(os.Environ(), Previous, Returned), extra...)
	return syscall.Exec(self, append([]string{self}, os.Args[1:]...), env)
}

// staged says which version a binary path is, if it is one Stage put there.
func (l Layout) staged(bin string) (string, bool) {
	dir := filepath.Dir(bin)
	if filepath.Clean(filepath.Dir(dir)) != filepath.Clean(l.Dir) {
		return "", false
	}
	return filepath.Base(dir), true
}

// maxAttempts is how many starts a new build gets to reach Good.
const maxAttempts = 3

// without drops the named variables from an environment.
func without(env []string, names ...string) []string {
	out := make([]string, 0, len(env))
next:
	for _, kv := range env {
		for _, n := range names {
			if strings.HasPrefix(kv, n+"=") {
				continue next
			}
		}
		out = append(out, kv)
	}
	return out
}

// OnProbation says whether this process was launched as a new build.
func OnProbation() bool { return os.Getenv(Previous) != "" }
