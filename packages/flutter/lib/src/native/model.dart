// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1

// The report payload cronosd sends, as much of it as the native renderer
// draws. The same JSON the web element reads (packages/charts/src/types.ts);
// each block keeps the names of every field it arrived with, so the renderer
// can tell a chart it fully understands from one carrying something it would
// silently drop.

typedef Json = Map<String, Object?>;

Json _map(Object? v) => v is Map ? Map<String, Object?>.from(v) : const {};
List<Json> _maps(Object? v) => v is List ? [for (final e in v) _map(e)] : const [];
List<String> _strings(Object? v) => v is List ? [for (final e in v) '$e'] : const [];
double _num(Object? v) => v is num ? v.toDouble() : 0;

class Report {
  Report(this.title, this.filters, this.blocks);

  factory Report.fromJson(Json j) => Report(
        '${j['title'] ?? ''}',
        [for (final f in _maps(j['filters'])) FilterDef.fromJson(f)],
        [for (final b in _maps(j['blocks'])) Block.fromJson(b)],
      );

  final String title;
  final List<FilterDef> filters;
  final List<Block> blocks;
}

class FilterDef {
  FilterDef(this.name, this.label, this.type, this.values, this.control);

  factory FilterDef.fromJson(Json j) => FilterDef('${j['name']}', '${j['label'] ?? j['name']}',
      '${j['type'] ?? 'string'}', _strings(j['values']), '${j['control'] ?? ''}');

  final String name;
  final String label;

  /// string, number, bool, date or enum.
  final String type;
  final List<String> values;
  final String control;
}

/// One block of a report. [fields] is every key it arrived with.
sealed class Block {
  Block(this.title, this.fields, this.ignored);

  factory Block.fromJson(Json j) {
    final title = '${j['title'] ?? ''}';
    final fields = j.keys.toSet();
    final ignored = _strings(_map(j['coverage'])['ignored']);
    return switch (j['kind']) {
      'stat' => StatBlock(title, fields, ignored, j),
      'text' => TextBlock(title, fields, ignored, '${j['value'] ?? ''}'),
      'table' => TableBlock(title, fields, ignored, j),
      'chart' => ChartBlock(title, fields, ignored, j),
      _ => OtherBlock(title, fields, ignored, '${j['kind']}'),
    };
  }

  final String title;
  final Set<String> fields;

  /// Report filters that do not reach this block's data.
  final List<String> ignored;
}

class Bar {
  Bar(this.label, this.value, this.formatted);

  factory Bar.fromJson(Json j) => Bar('${j['label'] ?? ''}', _num(j['value']), '${j['formatted'] ?? ''}');

  final String label;
  final double value;
  final String formatted;
}

List<Bar> _bars(Object? v) => [for (final b in _maps(v)) Bar.fromJson(b)];

class StatBlock extends Block {
  StatBlock(super.title, super.fields, super.ignored, Json j)
      : value = '${j['value'] ?? ''}',
        delta = j['delta'] is Map ? Delta.fromJson(_map(j['delta'])) : null,
        goal = j['goal'] is Map ? Goal.fromJson(_map(j['goal'])) : null,
        trend = _bars(j['trend']);

  final String value;
  final Delta? delta;
  final Goal? goal;
  final List<Bar> trend;
}

class Delta {
  Delta(this.value, this.up, this.good, this.label);

  factory Delta.fromJson(Json j) =>
      Delta('${j['value'] ?? ''}', j['dir'] == 'up', j['good'] == true, j['label'] as String?);

  final String value;
  final bool up;
  final bool good;
  final String? label;
}

class Goal {
  Goal(this.label, this.value, this.share, this.said);

  factory Goal.fromJson(Json j) =>
      Goal('${j['label'] ?? ''}', '${j['value'] ?? ''}', _num(j['share']), '${j['said'] ?? ''}');

  final String label;
  final String value;
  final double share;
  final String said;
}

class TextBlock extends Block {
  TextBlock(super.title, super.fields, super.ignored, this.value);

  final String value;
}

class TableColumn {
  TableColumn(this.label, this.right, this.bars, this.shades, this.fields);

  factory TableColumn.fromJson(Json j) => TableColumn(
        '${j['label'] ?? ''}',
        j['align'] == 'right',
        j['bars'] is List ? [for (final v in j['bars'] as List) _num(v)] : null,
        j['shades'] is List ? [for (final v in j['shades'] as List) (v as num?)?.toInt() ?? -1] : null,
        j.keys.toSet(),
      );

  final String label;
  final bool right;

  /// A data bar per row, -1 to 1 of the column's largest.
  final List<double>? bars;

  /// Each row's step on the heatmap ramp, from 0, or -1 for a plain cell.
  final List<int>? shades;
  final Set<String> fields;
}

class TableBlock extends Block {
  TableBlock(super.title, super.fields, super.ignored, Json j)
      : columns = [for (final c in _maps(j['columns'])) TableColumn.fromJson(c)],
        rows = [for (final r in (j['rows'] as List? ?? const [])) _strings(r)],
        total = (j['total'] as num?)?.toInt();

  TableBlock.rows(String title, this.columns, this.rows)
      : total = null,
        super(title, const {}, const []);

  final List<TableColumn> columns;
  final List<List<String>> rows;
  final int? total;
}

class Group {
  Group(this.label, this.slot, this.bars);

  factory Group.fromJson(Json j) => Group('${j['label'] ?? ''}', (j['slot'] as num?)?.toInt() ?? 0, _bars(j['bars']));

  final String label;
  final int slot;
  final List<Bar> bars;
}

class Tick {
  Tick(this.at, this.label);

  final double at;
  final String label;
}

class ValueAxis {
  ValueAxis(this.min, this.max, this.ticks);

  static ValueAxis? fromJson(Object? v) {
    if (v is! Map) return null;
    final j = _map(v);
    return ValueAxis(_num(j['min']), _num(j['max']),
        [for (final t in _maps(j['ticks'])) Tick(_num(t['at']), '${t['label'] ?? ''}')]);
  }

  final double min;
  final double max;
  final List<Tick> ticks;
}

/// The filter a click on a chart sets: on its x labels or its series.
class ChartPick {
  ChartPick(this.filter, this.onSeries, this.grain, this.values);

  factory ChartPick.fromJson(Json j) =>
      ChartPick('${j['filter']}', j['on'] == 'series', j['grain'] as String?, _strings(j['values']));

  final String filter;
  final bool onSeries;
  final String? grain;
  final List<String> values;
}

/// Says a chart's marks open the rows behind them.
class Drill {
  Drill(this.output, this.block, this.onX, this.onSeries);

  factory Drill.fromJson(Json j) {
    final on = _strings(j['on']);
    return Drill('${j['output']}', (j['block'] as num?)?.toInt() ?? 0, on.contains('x'), on.contains('series'));
  }

  final String output;
  final int block;
  final bool onX;
  final bool onSeries;
}

class ChartBlock extends Block {
  ChartBlock(super.title, super.fields, super.ignored, Json j)
      : chart = '${j['chart'] ?? ''}',
        series = _bars(j['series']),
        groups = [for (final g in _maps(j['groups'])) Group.fromJson(g)],
        stacked = j['stacked'] == true,
        percent = j['percent'] == true,
        facets = j['facets'] == true,
        totals = _bars(j['totals']),
        yAxis = ValueAxis.fromJson(j['yAxis']),
        picks = [for (final p in _maps(j['picks'])) ChartPick.fromJson(p)],
        drill = j['drill'] is Map ? Drill.fromJson(_map(j['drill'])) : null;

  final String chart;
  final List<Bar> series;
  final List<Group> groups;
  final bool stacked;
  final bool percent;
  final bool facets;
  final List<Bar> totals;
  final ValueAxis? yAxis;
  final List<ChartPick> picks;
  final Drill? drill;

  /// The x labels, from the series or the first group.
  List<String> get labels =>
      [for (final b in (groups.isNotEmpty ? groups.first.bars : series)) b.label];
}

/// A block kind this package has never heard of.
class OtherBlock extends Block {
  OtherBlock(super.title, super.fields, super.ignored, this.kind);

  final String kind;
}

/// The rows behind a chart's mark.
class MarkRows {
  MarkRows(this.title, this.table, this.more);

  factory MarkRows.fromJson(Json j) => MarkRows(
        '${j['title'] ?? ''}',
        TableBlock.rows(
          '${j['title'] ?? ''}',
          [for (final c in _maps(j['columns'])) TableColumn.fromJson(c)],
          [for (final r in (j['rows'] as List? ?? const [])) _strings(r)],
        ),
        j['more'] == true,
      );

  final String title;
  final TableBlock table;
  final bool more;
}
