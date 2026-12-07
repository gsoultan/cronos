// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// OrgMember is one person as an organization sees them.

package identity

import "time"

/*
OrgMember is somebody who can reach anything in an organization: an account
that lives there, or one that lives elsewhere and holds a membership in one of
its projects.

Only what the organization owns about them. An account from another tenant
appears with its address and the projects it holds here, and nothing about
where it lives — that is the other tenant's to know.
*/
type OrgMember struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name,omitempty"`
	// OrgRole is owner or admin where they administer the organization, and
	// empty for everybody else.
	OrgRole string `json:"orgRole,omitempty"`
	// Projects are this organization's projects they have a grant in, by name,
	// with the role held there. Their home project first, where it is here.
	Projects []ProjectGrant `json:"projects"`
	// Guest is an account that lives in another organization.
	Guest    bool       `json:"guest,omitempty"`
	LastSeen *time.Time `json:"lastSeen,omitempty"`
	Disabled bool       `json:"disabled,omitempty"`
}

// ProjectGrant is one project somebody may enter, and as what.
type ProjectGrant struct {
	Project string `json:"project"`
	Role    string `json:"role"`
}
