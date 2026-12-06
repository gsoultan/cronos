// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Worker is one enrolled machine, what it serves, and when it was last heard.

package worker

import (
	"fmt"
	"strings"
	"time"
)

// Online is how recently a worker must have checked in to count as online.
// Three of its check-ins, so one lost request does not flap the status.
const Online = 90 * time.Second

// Worker is one machine the platform hands work to.
type Worker struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Serves    []Serve   `json:"serves"`
	CreatedAt time.Time `json:"createdAt"`
	CreatedBy string    `json:"createdBy"`
	// Enrolled is whether a machine has traded its token for a key yet.
	Enrolled bool       `json:"enrolled"`
	LastSeen *time.Time `json:"lastSeen,omitempty"`
	Version  string     `json:"version,omitempty"`
}

// IsOnline says whether the worker checked in recently enough to be trusted
// with work now.
func (w Worker) IsOnline(now time.Time) bool {
	return w.LastSeen != nil && now.Sub(*w.LastSeen) < Online
}

// ServesProject says whether this worker may hold the project's data at all.
// Every path that hands a worker anything asks this first.
func (w Worker) ServesProject(org, project string) bool {
	for _, s := range w.Serves {
		if s.Org == org && s.Project == project {
			return true
		}
	}
	return false
}

// Validate checks the name and each serve, and that no project or address is
// listed twice.
func (w Worker) Validate() error {
	name := strings.TrimSpace(w.Name)
	if name == "" || len(name) > 64 || !plain(name) {
		return fmt.Errorf("%w: a worker is named with letters, digits and hyphens", ErrInvalid)
	}
	seen, hosts := map[string]bool{}, map[string]bool{}
	for _, s := range w.Serves {
		if err := s.Validate(); err != nil {
			return err
		}
		if seen[s.Org+"/"+s.Project] {
			return fmt.Errorf("%w: %s/%s is listed twice", ErrInvalid, s.Org, s.Project)
		}
		if s.Host != "" && hosts[s.Host] {
			return fmt.Errorf("%w: %s is given to two projects", ErrHostTaken, s.Host)
		}
		seen[s.Org+"/"+s.Project], hosts[s.Host] = true, s.Host != ""
	}
	return nil
}

// plain is a name with no dots: letters, digits and hyphens.
func plain(name string) bool {
	for _, r := range name {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-') {
			return false
		}
	}
	return name[0] != '-' && name[len(name)-1] != '-'
}
