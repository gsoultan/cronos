// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Stage checks an archive against its checksum and unpacks the binary.

package selfupdate

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// binaryLimit bounds the unpacked binary: cronosd is about 40 MB.
const binaryLimit = 512 << 20

/*
Stage puts one release's binary at Binary(version, name).

The archive is checked against its line in sums before a byte of it is read —
sums having been checked against its signature by the caller — and the binary
is then asked its version. A binary that does not answer, or answers with
another number, is not the release it claims to be (a mislabelled archive, a
mirror's mistake) and is removed rather than pointed at.
*/
func (l Layout) Stage(ctx context.Context, version, name, archiveName string, archive, sums []byte) error {
	if err := matches(archiveName, archive, sums); err != nil {
		return err
	}
	bin, err := unpack(archive, name)
	if err != nil {
		return err
	}
	dest := l.Binary(version, name)
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	tmp := dest + ".tmp"
	if err := os.WriteFile(tmp, bin, 0o755); err != nil {
		return err
	}
	out, err := exec.CommandContext(ctx, tmp, "-version").Output()
	if err != nil || !strings.Contains(string(out), strings.TrimPrefix(version, "v")) {
		_ = os.Remove(tmp)
		return fmt.Errorf("selfupdate: the staged binary says %q, not %s", strings.TrimSpace(string(out)), version)
	}
	return os.Rename(tmp, dest)
}

// matches checks the archive's SHA-256 against its line in SHA256SUMS.
func matches(name string, archive, sums []byte) error {
	sum := sha256.Sum256(archive)
	got := hex.EncodeToString(sum[:])
	sc := bufio.NewScanner(bytes.NewReader(sums))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) == 2 && strings.TrimPrefix(f[1], "*") == name {
			if f[0] != got {
				return fmt.Errorf("selfupdate: %s does not match its checksum", name)
			}
			return nil
		}
	}
	return fmt.Errorf("selfupdate: SHA256SUMS has no line for %s", name)
}

// unpack reads the one file called name out of a .tar.gz.
func unpack(archive []byte, name string) ([]byte, error) {
	gz, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return nil, err
	}
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return nil, fmt.Errorf("selfupdate: the archive holds no %s", name)
		}
		if err != nil {
			return nil, err
		}
		if h.Typeflag == tar.TypeReg && filepath.Base(h.Name) == name {
			b, err := io.ReadAll(io.LimitReader(tr, binaryLimit+1))
			if err != nil {
				return nil, err
			}
			if len(b) > binaryLimit {
				return nil, errors.New("selfupdate: the binary is implausibly large")
			}
			return b, nil
		}
	}
}
