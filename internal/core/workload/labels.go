// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Labels is which report, block and caller a query ran for, carried in a context.

package workload

import "context"

// Labels is which report, block and caller a query ran for.
//
// Carried in the context rather than passed down, because the executor that
// times a query sits several calls below the code that knows which report it
// belongs to, and threading three strings through every block kind is a
// change to forty signatures for a label.
type Labels struct {
	Report string
	Block  string
	Origin Origin
}

type labelsKey struct{}

// From reads the labels a context carries. The zero Labels if none.
func From(ctx context.Context) Labels {
	l, _ := ctx.Value(labelsKey{}).(Labels)
	return l
}

// WithReport names the report the queries under ctx run for.
func WithReport(ctx context.Context, report string) context.Context {
	l := From(ctx)
	l.Report = report
	return context.WithValue(ctx, labelsKey{}, l)
}

// WithBlock names the block the queries under ctx run for.
func WithBlock(ctx context.Context, block string) context.Context {
	l := From(ctx)
	l.Block = block
	return context.WithValue(ctx, labelsKey{}, l)
}

// WithOrigin says what asked for the queries under ctx.
func WithOrigin(ctx context.Context, o Origin) context.Context {
	l := From(ctx)
	l.Origin = o
	return context.WithValue(ctx, labelsKey{}, l)
}
