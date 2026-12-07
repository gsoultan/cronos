// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests that only the archive SHA256SUMS names, holding the build it claims to
// be, is staged.

package selfupdate

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"testing"
)

// archive is a .tar.gz holding a script that answers -version with says.
func archive(t *testing.T, says string) []byte {
	t.Helper()
	script := []byte("#!/bin/sh\necho 'cronos " + says + " (abc, built today)'\n")
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	_ = tw.WriteHeader(&tar.Header{Name: "LICENSE", Mode: 0o644, Size: 2, Typeflag: tar.TypeReg})
	_, _ = tw.Write([]byte("no"))
	_ = tw.WriteHeader(&tar.Header{Name: "cronosd", Mode: 0o755, Size: int64(len(script)), Typeflag: tar.TypeReg})
	_, _ = tw.Write(script)
	_ = tw.Close()
	_ = gz.Close()
	return buf.Bytes()
}

func sums(name string, data []byte) []byte {
	s := sha256.Sum256(data)
	return []byte("0000  other.tar.gz\n" + hex.EncodeToString(s[:]) + "  " + name + "\n")
}

func TestTheArchiveTheSumsNameIsStaged(t *testing.T) {
	l := In(t.TempDir())
	a := archive(t, "2.2.0")
	const name = "cronos_2.2.0_linux_amd64.tar.gz"
	if err := l.Stage(context.Background(), "v2.2.0", "cronosd", name, a, sums(name, a)); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(l.Binary("v2.2.0", "cronosd")); err != nil {
		t.Fatal(err)
	}
}

func TestAnArchiveThatDoesNotMatchIsRefused(t *testing.T) {
	l := In(t.TempDir())
	a := archive(t, "2.2.0")
	const name = "cronos_2.2.0_linux_amd64.tar.gz"
	other := archive(t, "6.6.6")
	if err := l.Stage(context.Background(), "v2.2.0", "cronosd", name, other, sums(name, a)); err == nil {
		t.Fatal("an archive that is not the one signed for was staged")
	}
	if err := l.Stage(context.Background(), "v2.2.0", "cronosd", name, a, sums("another.tar.gz", a)); err == nil {
		t.Fatal("an archive the sums do not name was staged")
	}
}

func TestABinaryThatIsAnotherVersionIsRefused(t *testing.T) {
	l := In(t.TempDir())
	a := archive(t, "2.1.9")
	const name = "cronos_2.2.0_linux_amd64.tar.gz"
	if err := l.Stage(context.Background(), "v2.2.0", "cronosd", name, a, sums(name, a)); err == nil {
		t.Fatal("a mislabelled build was staged")
	}
	if _, err := os.Stat(l.Binary("v2.2.0", "cronosd")); err == nil {
		t.Fatal("the mislabelled binary was left behind")
	}
}

func TestStartsAreCountedUntilABuildIsGood(t *testing.T) {
	l := In(t.TempDir())
	if l.Attempt("v2.2.0") != 1 || l.Attempt("v2.2.0") != 2 || l.Good("v2.2.0") {
		t.Fatal("attempts are not counted")
	}
	_ = l.MarkGood("v2.2.0")
	_ = l.MarkFailed("v2.2.0", "x")
	l.Forget("v2.2.0")
	if _, failed := l.Failed("v2.2.0"); failed || l.Attempt("v2.2.0") != 1 || !l.Good("v2.2.0") {
		t.Fatal("Forget did not clear the failure and the count")
	}
}
