// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Backdrops draws a basemap for paper.

package run

import (
	"context"

	"github.com/gsoultan/cronos/internal/core/definition"
)

/*
Backdrops draws a basemap for paper: the tiles under a map's box, stitched
into one picture the typesetter places behind the marks.

Asked of the Basemaps a Service was given, when it can. Only a basemap whose
tiles the deployment may print answers with one — its own tile server's; a
provider's tiles are requested by a reader's browser under that provider's
terms, and none of those terms is a server printing them into a document that
is mailed to five thousand people. For those it answers nil, and the map is
printed without its basemap as it always was.
*/
type Backdrops interface {
	Backdrop(ctx context.Context, b definition.Basemap, around Bounds) (*Backdrop, error)
}

// Backdrop is a basemap as one picture: exactly the box a printed map is
// drawn in, and the credit its tiles require.
type Backdrop struct {
	// Image is a JPEG or a PNG.
	Image       []byte
	Attribution string
}
