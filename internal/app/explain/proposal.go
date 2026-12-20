// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// block checks a proposal against its dataset and writes it as a report block.

package explain

import (
	"github.com/gsoultan/cronos/internal/core/definition"
)

// block is p as a report block, or ErrDeclined where any part of it does not
// fit ds.
func (p proposal) block(ds definition.Dataset) (definition.Block, error) {
	title := clip(p.Title)
	switch p.Kind {
	case "chart":
		return p.chart(ds, title)
	case "stat":
		if !plays(ds, p.Value, definition.Measure) {
			return definition.Block{}, ErrDeclined
		}
		return definition.Block{Kind: definition.StatBlock, Label: title,
			Value: definition.MeasureRef{Field: p.Value}}, nil
	case "table":
		return p.table(ds, title)
	}
	return definition.Block{}, ErrDeclined
}

func (p proposal) chart(ds definition.Dataset, title string) (definition.Block, error) {
	chart, ok := proposable[p.Chart]
	if !ok || !plays(ds, p.X, definition.Dimension) || !plays(ds, p.Y, definition.Measure) ||
		(p.Series != "" && !plays(ds, p.Series, definition.Dimension)) {
		return definition.Block{}, ErrDeclined
	}
	x := definition.DimensionRef{Field: p.X}
	if f, _ := ds.Field(p.X); dated(f) {
		x.Grain = "month"
		if grains[p.Grain] {
			x.Grain = p.Grain
		}
	}
	blk := definition.Block{Kind: definition.ChartBlock, Title: title, Chart: chart,
		X: x, Y: definition.MeasureRef{Field: p.Y}}
	// A pie of several series is several pies, which is not what anybody
	// asking for shares meant.
	if p.Series != "" && chart != definition.PieChart && chart != definition.DonutChart {
		blk.Series = definition.DimensionRef{Field: p.Series}
	}
	return blk, nil
}

func (p proposal) table(ds definition.Dataset, title string) (definition.Block, error) {
	if len(p.Columns) == 0 || len(p.Columns) > mostColumns {
		return definition.Block{}, ErrDeclined
	}
	for _, c := range p.Columns {
		if !plays(ds, c, "") {
			return definition.Block{}, ErrDeclined
		}
	}
	blk := definition.Block{Kind: definition.TableBlock, Title: title, Columns: p.Columns}
	if p.Sort != "" {
		if !plays(ds, p.Sort, "") {
			return definition.Block{}, ErrDeclined
		}
		dir := "asc"
		if p.Dir == "desc" {
			dir = "desc"
		}
		blk.Sort = []definition.SortKey{{Field: p.Sort, Dir: dir}}
	}
	return blk, nil
}

// plays says whether name is a visible field of ds in the given role; an
// empty role is any.
func plays(ds definition.Dataset, name string, role definition.Role) bool {
	f, ok := ds.Field(name)
	return ok && !f.Hidden && (role == "" || f.Role == role)
}

// dated is a field a chart buckets by a grain.
func dated(f definition.Field) bool {
	return f.Type == "date" || f.Type == "timestamp" || f.Type == "datetime"
}
