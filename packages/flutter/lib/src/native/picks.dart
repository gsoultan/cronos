// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1

// What a click on a chart filters to: packages/charts/src/picks.ts, in Dart,
// so a native chart and the web one set the same filter for the same mark.

import '../filter.dart';
import 'model.dart';

const _months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];

String _iso(int y, int m, int d) => DateTime.utc(y, m + 1, d).toIso8601String().substring(0, 10);

/// The first and last day a date label covers at a grain, or null.
(String, String)? dateSpan(String label, String grain) {
  switch (grain) {
    case 'day':
      final m = RegExp(r'^(\d{4})-(\d{2})-(\d{2})').firstMatch(label);
      if (m == null) return null;
      final d = '${m[1]}-${m[2]}-${m[3]}';
      return (d, d);
    case 'month':
      final m = RegExp(r'^([A-Z][a-z]{2}) (\d{4})$').firstMatch(label);
      final at = m == null ? -1 : _months.indexOf(m[1]!);
      if (m == null || at < 0) return null;
      final y = int.parse(m[2]!);
      return (_iso(y, at, 1), _iso(y, at + 1, 0));
    case 'quarter':
      final m = RegExp(r'^Q([1-4]) (\d{4})$').firstMatch(label);
      if (m == null) return null;
      final y = int.parse(m[2]!);
      final first = (int.parse(m[1]!) - 1) * 3;
      return (_iso(y, first, 1), _iso(y, first + 3, 0));
    case 'year':
      final m = RegExp(r'^(\d{4})$').firstMatch(label);
      if (m == null) return null;
      final y = int.parse(m[1]!);
      return (_iso(y, 0, 1), _iso(y, 11, 31));
  }
  return null;
}

/// The filter value a click on [label] sets through [pick], or null.
CronosFilter? valueOf(ChartPick pick, String label) {
  final grain = pick.grain;
  if (grain == null) return CronosFilter('in', [label]);
  final span = dateSpan(label, grain);
  return span == null ? null : CronosFilter('between', [span.$1, span.$2]);
}

/// What a reader can do with one mark: filter to it, or open its rows.
class MarkAction {
  const MarkAction.filter(this.text, this.filter, this.value) : rows = null;
  const MarkAction.rows(this.text, this.rows)
      : filter = null,
        value = null;

  final String text;
  final String? filter;
  final CronosFilter? value;

  /// x and series labels, for a rows request.
  final ({String? x, String? series})? rows;
}

List<MarkAction> actionsFor(ChartBlock b, {required String x, String? series}) => [
      for (final p in b.picks)
        if (valueOf(p, p.onSeries ? (series ?? '') : x) case final v?)
          if (!p.onSeries || series != null) MarkAction.filter('Filter to ${p.onSeries ? series : x}', p.filter, v),
      if (b.drill case final d?)
        if (d.onX || (d.onSeries && series != null))
          MarkAction.rows('Show the rows behind ${series == null ? x : '$x · $series'}',
              (x: d.onX ? x : null, series: d.onSeries ? series : null)),
    ];
