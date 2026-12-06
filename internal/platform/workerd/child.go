// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// child is one organization's cronosd, run as its own process.

package workerd

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/gsoultan/cronos/internal/core/worker"
)

// child is one running cronosd.
type child struct {
	addr string
	// relay is where the process answers this worker's relayed queries, on
	// loopback only and with token, never through the front door.
	relay string
	token string
	cmd   *exec.Cmd
	done  chan struct{}
}

// startChild runs the organization's cronosd and waits until it answers ready.
func startChild(ctx context.Context, cfg Config, o *org, self string, log *slog.Logger) (*child, error) {
	addr, err := freeAddr()
	if err != nil {
		return nil, err
	}
	relay, err := freeAddr()
	if err != nil {
		return nil, err
	}
	c := &child{addr: addr, relay: relay, token: worker.NewKey(), done: make(chan struct{})}
	c.cmd = exec.Command(cfg.Self, "serve")
	c.cmd.Env = childEnv(o, c, self)
	c.cmd.Stdout, c.cmd.Stderr = os.Stdout, os.Stderr
	if err := c.cmd.Start(); err != nil {
		return nil, err
	}
	cmd := c.cmd
	go func() { _ = cmd.Wait(); close(c.done) }()
	if err := c.ready(ctx); err != nil {
		c.stop()
		return nil, fmt.Errorf("%s's process did not start: %w", o.name, err)
	}
	log.Info("organization serving", "org", o.name, "projects", o.projects, "pid", cmd.Process.Pid)
	return c, nil
}

/*
childEnv is everything the organization's process is told.

Built from nothing but what it needs and the operator's settings that apply to
any cronosd (where Typst is, the log level). The worker's own key and the
platform address are deliberately absent: the organization's process never
talks to the platform, so it holds nothing that could.
*/
func childEnv(o *org, c *child, self string) []string {
	var env []string
	for _, kv := range os.Environ() {
		name, _, _ := strings.Cut(kv, "=")
		// The secrets folder too: a source's password can be kept on the
		// worker alone, under <dir>/<org>/<project>/<name>, never on the
		// platform. Each process reads only its own organization's projects.
		if !strings.HasPrefix(name, "CRONOS_") || name == "CRONOS_TYPST_BIN" || name == "CRONOS_LOG_LEVEL" ||
			name == "CRONOS_SECRETS_DIR" {
			env = append(env, kv)
		}
	}
	var projects []string
	for _, p := range o.projects {
		projects = append(projects, o.name+"/"+p)
	}
	return append(env,
		"CRONOS_ADDR="+c.addr,
		"CRONOS_STORE_DRIVER=sqlite",
		"CRONOS_STORE_DSN=file:"+filepath.Join(o.dir, "store.db"),
		"CRONOS_DEFINITIONS="+filepath.Join(o.dir, "definitions"),
		"CRONOS_PROJECTS="+strings.Join(projects, ","),
		"CRONOS_SECRETS_KEY="+o.keys.Secrets,
		"CRONOS_SIGNING_KEY="+o.keys.Signing,
		"CRONOS_EMBED_KEY="+o.keys.Embed,
		"CRONOS_VIEW_ONLY=1",
		// Schedules run on the platform, once, reading a worker's sources
		// through it. A worker running them too would deliver twice.
		"CRONOS_SCHEDULER=0",
		// Which sources are this worker's to open and to answer for.
		"CRONOS_WORKER_NAME="+self,
		"CRONOS_RELAY_ADDR="+c.relay,
		"CRONOS_RELAY_TOKEN="+c.token,
	)
}

func (c *child) ready(ctx context.Context) error {
	deadline := time.Now().Add(60 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case <-c.done:
			return fmt.Errorf("it exited")
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(200 * time.Millisecond):
		}
		resp, err := http.Get("http://" + c.addr + "/v1/ready")
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
		}
	}
	return fmt.Errorf("not ready within a minute")
}

// stop asks the process to finish what it is doing, as cronosd does on
// SIGTERM, and kills it if it has not within a minute.
func (c *child) stop() {
	_ = c.cmd.Process.Signal(syscall.SIGTERM)
	select {
	case <-c.done:
	case <-time.After(60 * time.Second):
		_ = c.cmd.Process.Kill()
		<-c.done
	}
}

// exited says whether the process has stopped on its own.
func (c *child) exited() bool {
	select {
	case <-c.done:
		return true
	default:
		return false
	}
}

func freeAddr() (string, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	defer l.Close()
	return l.Addr().String(), nil
}
