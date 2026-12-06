// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// The worker's own key: read from its directory, or enrolled for once.

package workerd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gsoultan/cronos/internal/adapter/platformlink"
	"github.com/gsoultan/cronos/internal/core/worker"
)

/*
key returns the worker's key, enrolling with the token if there is none yet.

The key is written before it is used, 0600, so a worker that crashes between
enrolling and its first sync does not need a new token: the token is spent the
moment the platform answers.
*/
func key(ctx context.Context, cfg Config, link *platformlink.Client) (string, error) {
	path := filepath.Join(cfg.Dir, "key")
	if raw, err := os.ReadFile(path); err == nil {
		if k := strings.TrimSpace(string(raw)); worker.IsKey(k) {
			return k, nil
		}
		return "", fmt.Errorf("%s does not hold a worker key", path)
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	if cfg.Enroll == "" {
		return "", fmt.Errorf("this worker is not enrolled: set CRONOS_ENROLL to the token the platform gave")
	}
	_, k, err := link.Enroll(ctx, cfg.Enroll)
	if err != nil {
		return "", fmt.Errorf("enrolling: %w", err)
	}
	if err := os.MkdirAll(cfg.Dir, 0o700); err != nil {
		return "", err
	}
	return k, os.WriteFile(path, []byte(k+"\n"), 0o600)
}
