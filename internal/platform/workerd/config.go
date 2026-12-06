// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Config is how a worker is told where its platform is and where to keep its
// copy.

package workerd

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Config is a worker's settings.
type Config struct {
	// Platform is the platform's address, https://cronos.example.com.
	Platform string
	// Enroll is the one-time token, needed only until the worker has a key.
	Enroll string
	// Dir holds the key and one folder per organization.
	Dir string
	// Addr is where viewers reach the worker.
	Addr string
	// Every is how often the worker checks in and syncs.
	Every time.Duration
	// Self is the binary to run each organization's cronosd with.
	Self string
	// Portal is the built portal, served to viewers at every address. Empty
	// where there is none, and then an address answers the API only.
	Portal string
}

// FromEnv reads the configuration.
func FromEnv() (Config, error) {
	cfg := Config{
		Platform: os.Getenv("CRONOS_PLATFORM"),
		Enroll:   os.Getenv("CRONOS_ENROLL"),
		Dir:      env("CRONOS_WORKER_DIR", "/var/lib/cronos-worker"),
		Addr:     env("CRONOS_ADDR", ":8090"),
		Every:    30 * time.Second,
		Portal:   portalDir(os.Getenv("CRONOS_PORTAL_DIR")),
	}
	if v := os.Getenv("CRONOS_SYNC_EVERY"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil || d < time.Second {
			return Config{}, fmt.Errorf("CRONOS_SYNC_EVERY: %q is not a duration of a second or more", v)
		}
		cfg.Every = d
	}
	if cfg.Platform == "" {
		return Config{}, fmt.Errorf("CRONOS_PLATFORM is required: the platform this worker belongs to")
	}
	self, err := os.Executable()
	if err != nil {
		return Config{}, err
	}
	cfg.Self = self
	cfg.Dir, err = filepath.Abs(cfg.Dir)
	return cfg, err
}

func env(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}

// portalDir is the portal the image ships, unless told otherwise.
func portalDir(set string) string {
	if set != "" {
		return set
	}
	if _, err := os.Stat("/srv/portal/index.html"); err == nil {
		return "/srv/portal"
	}
	return ""
}
