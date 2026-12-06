// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Options are the operator settings for reaching Google.

package google

import "net/http"

// DefaultAPI is where Google serves the Sheets API.
const DefaultAPI = "https://sheets.googleapis.com"

/*
Options are the operator's settings for reaching Google, not a definition's.

API is here and not on the datasource because the access token goes wherever
it points, and the people who can edit a datasource are not all people who
could read the key it is sealed with. A deployment behind an egress proxy, or
one testing against a stand-in, sets it once for every source.
*/
type Options struct {
	// API is the Sheets API's base URL. Empty is DefaultAPI.
	API string
	// HTTP is the client requests go through. Nil is one bounded by the
	// source's statement timeout.
	HTTP *http.Client
}
