// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// How says whether this server can replace its own binary.

package selfupdate

import (
	"os"
)

// Ways a server is updated.
const (
	// InPlace stages and restarts into a release by itself.
	InPlace = "in-place"
	// Container cannot: its image is replaced by whatever deployed it.
	Container = "container"
	// ByHand has nowhere to stage: the state directory is not writable.
	ByHand = "by-hand"
)

// How decides, from what the process can see.
func How(state string) string {
	for _, marker := range []string{"/.dockerenv", "/run/.containerenv"} {
		if _, err := os.Stat(marker); err == nil {
			return Container
		}
	}
	if os.Getenv("KUBERNETES_SERVICE_HOST") != "" {
		return Container
	}
	if err := os.MkdirAll(state, 0o755); err != nil {
		return ByHand
	}
	probe, err := os.CreateTemp(state, ".probe-")
	if err != nil {
		return ByHand
	}
	probe.Close()
	_ = os.Remove(probe.Name())
	return InPlace
}
