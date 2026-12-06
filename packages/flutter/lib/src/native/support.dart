// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1

import 'model.dart';

/* What the native renderer draws, field by field.

   An allow-list of fields rather than of chart types, because the server adds
   to a chart type without renaming it: a line grew forecasts, steps and
   reference lines, each a field on the same `line`. A native line that drew
   such a block would draw it without the forecast and say nothing — the
   failure the web element's own history warns about. So a block with any
   field not named here is one the native renderer does not draw, and `auto`
   shows the report on the web instead. */

const _common = {'kind', 'title', 'coverage'};

const _chartFields = {
  ..._common, 'chart', 'series', 'groups', 'stacked', 'percent', 'totals', 'yAxis', 'xAxis', 'picks', 'drill',
};

const _charts = {'bar', 'column', 'line', 'area', 'pie', 'donut'};

/// Whether the native renderer draws this block in full.
bool drawsNatively(Block b) => switch (b) {
      StatBlock() => b.fields.difference({..._common, 'value', 'delta', 'goal', 'trend'}).isEmpty,
      TextBlock() => b.fields.difference({..._common, 'value'}).isEmpty,
      TableBlock() => b.fields.difference({..._common, 'columns', 'rows', 'total'}).isEmpty &&
          b.columns.every((c) => c.fields.difference({'label', 'align', 'bars', 'shades'}).isEmpty),
      ChartBlock() => _charts.contains(b.chart) && b.fields.difference(_chartFields).isEmpty && !b.facets && _fits(b),
      OtherBlock() => false,
    };

/// Whether the native renderer draws every block of this report.
bool drawsReportNatively(Report r) => r.blocks.every(drawsNatively);

/* The shapes the native charts draw. A bar, pie or donut is one series; a
   chart that dips below zero needs the web element's axis, which draws a
   baseline through the middle. */
bool _fits(ChartBlock b) {
  final single = b.chart == 'bar' || b.chart == 'pie' || b.chart == 'donut';
  if (single && b.groups.isNotEmpty) return false;
  final values = [...b.series, for (final g in b.groups) ...g.bars].map((v) => v.value);
  if (b.chart != 'line' && values.any((v) => v < 0)) return false;
  return true;
}
