// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// BlockWidth is how much of a report's row a chart takes.

package definition

import "fmt"

// BlockWidth is how much of a report's row a chart takes: the whole of it, or
// half, beside its neighbour. Empty leaves it to the viewer, which is what
// every report did before an author could say: the portal sets charts two to
// a row and the embed gives most of them the row.
//
// A width belongs to the reader's screen. A page is one column, so the PDF and
// the workbook have nothing to honour and ignore it, as a renderer ignores any
// property it cannot.
type BlockWidth string

const (
	FullWidth BlockWidth = "full"
	HalfWidth BlockWidth = "half"
)

// validateWidth accepts a width on a chart, where there is a row to share.
// A table, a pivot and a text block take their row already, and figures share
// a strip of their own.
func (b Block) validateWidth(output string, i int) error {
	switch {
	case b.Width == "":
		return nil
	case b.Width != FullWidth && b.Width != HalfWidth:
		return fmt.Errorf("%w: %s %s %d has width %q, want full or half", ErrInvalid, output, b.Kind, i, b.Width)
	case b.Kind != ChartBlock:
		return fmt.Errorf("%w: %s %s %d has a width, which only a chart takes", ErrInvalid, output, b.Kind, i)
	}
	return nil
}
