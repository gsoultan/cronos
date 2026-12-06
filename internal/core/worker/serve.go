// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Serve is one project a worker serves, and the address it answers at.

package worker

import (
	"fmt"
	"regexp"
	"strings"
)

// Serve is one project a worker serves, at one address.
type Serve struct {
	Org     string `json:"org"`
	Project string `json:"project"`
	// Host is the public address viewers use, such as dashboard.mulford.id.
	// Empty means the worker runs this project's work without serving
	// viewers at an address of its own.
	Host string `json:"host,omitempty"`
}

// hostname is a DNS name: labels of letters, digits and hyphens, at least two.
var hostname = regexp.MustCompile(
	`^([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)

// Normal is the address lower-cased and trimmed, with no port.
func Normal(host string) string {
	host = strings.ToLower(strings.TrimSpace(host))
	if i := strings.LastIndexByte(host, ':'); i >= 0 && !strings.Contains(host[i:], "]") {
		host = host[:i]
	}
	return strings.TrimSuffix(host, ".")
}

// Validate says whether the serve names a project and, if it has one, a host
// that is a DNS name.
func (s Serve) Validate() error {
	if strings.TrimSpace(s.Org) == "" || strings.TrimSpace(s.Project) == "" {
		return fmt.Errorf("%w: a served project needs an organization and a project", ErrInvalid)
	}
	if s.Host != "" && (len(s.Host) > 253 || !hostname.MatchString(s.Host)) {
		return fmt.Errorf("%w: %q is not a host name", ErrInvalid, s.Host)
	}
	return nil
}

// Same says whether two serves name the same project.
func (s Serve) Same(o Serve) bool { return s.Org == o.Org && s.Project == o.Project }
