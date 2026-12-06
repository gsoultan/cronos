// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1

import 'dart:math' as math;

// ignore: deprecated_member_use
import 'package:flutter/material.dart';

import 'model.dart';
import 'palette.dart';

/// A reader tapped a mark: its x label, and its series when the chart has
/// several.
typedef OnMark = void Function(String x, String? series);

/// The chart for a block the native renderer draws.
Widget chartView(ChartBlock b, CronosPalette palette, OnMark onMark) => switch (b.chart) {
      'bar' => BarView(b, palette: palette, onMark: onMark),
      'column' => ColumnView(b, palette: palette, onMark: onMark),
      'line' || 'area' => LineView(b, palette: palette, onMark: onMark),
      _ => PieView(b, palette: palette, onMark: onMark),
    };

/// The series a chart draws: its groups, or its one series as a group.
List<Group> _groupsOf(ChartBlock b) => b.groups.isNotEmpty ? b.groups : [Group('', 0, b.series)];

class _Legend extends StatelessWidget {
  const _Legend(this.groups, this.palette);

  final List<Group> groups;
  final CronosPalette palette;

  @override
  Widget build(BuildContext context) {
    if (groups.length < 2) return const SizedBox.shrink();
    final style = Theme.of(context).textTheme.bodySmall;
    return Padding(
      padding: const EdgeInsets.only(top: 10),
      child: Wrap(spacing: 14, runSpacing: 6, children: [
        for (final g in groups)
          Row(mainAxisSize: MainAxisSize.min, children: [
            Container(width: 10, height: 10, decoration: BoxDecoration(color: palette.slot(g.slot), shape: BoxShape.circle)),
            const SizedBox(width: 6),
            Text(g.label, style: style),
          ]),
      ]),
    );
  }
}

/// Horizontal bars, one per label, each with its figure.
class BarView extends StatelessWidget {
  const BarView(this.block, {super.key, required this.palette, required this.onMark});

  final ChartBlock block;
  final CronosPalette palette;
  final OnMark onMark;

  @override
  Widget build(BuildContext context) {
    final bars = block.series;
    final most = bars.fold<double>(0, (m, b) => math.max(m, b.value));
    final style = Theme.of(context).textTheme.bodySmall;
    return Column(children: [
      for (final b in bars)
        Semantics(
          button: true,
          label: '${b.label}: ${b.formatted}',
          child: InkWell(
            onTap: () => onMark(b.label, null),
            borderRadius: BorderRadius.circular(6),
            child: Padding(
              padding: const EdgeInsets.symmetric(vertical: 5),
              child: Row(children: [
                SizedBox(width: 92, child: Text(b.label, style: style, overflow: TextOverflow.ellipsis)),
                Expanded(
                  child: LayoutBuilder(builder: (context, box) {
                    final w = most <= 0 ? 0.0 : box.maxWidth * 0.72 * (b.value / most);
                    return Row(children: [
                      Container(width: w, height: 22, decoration: BoxDecoration(color: palette.slot(0).withValues(alpha: 0.85), borderRadius: BorderRadius.circular(3))),
                      const SizedBox(width: 8),
                      Flexible(child: Text(b.formatted, style: style, overflow: TextOverflow.ellipsis)),
                    ]);
                  }),
                ),
              ]),
            ),
          ),
        ),
    ]);
  }
}

/// The value range a vertical chart draws, from the server's axis when it
/// sent one.
(double, double, List<Tick>) _scale(ChartBlock b, double fallbackMax) {
  final axis = b.yAxis;
  if (b.percent) return (0, 1, [for (var i = 0; i <= 4; i++) Tick(i / 4, '${i * 25}%')]);
  if (axis != null && axis.max > axis.min) return (axis.min, axis.max, axis.ticks);
  return (0, fallbackMax <= 0 ? 1 : fallbackMax, const []);
}

/// Labels along the bottom, thinned so they never collide.
class _XLabels extends StatelessWidget {
  const _XLabels(this.labels);

  final List<String> labels;

  @override
  Widget build(BuildContext context) {
    final style = Theme.of(context).textTheme.labelSmall;
    return LayoutBuilder(builder: (context, box) {
      final fits = math.max(1, (box.maxWidth / 56).floor());
      final every = (labels.length / fits).ceil();
      return Row(children: [
        for (var i = 0; i < labels.length; i++)
          Expanded(
            child: i % every == 0
                ? Text(labels[i], style: style, textAlign: TextAlign.center, maxLines: 1, overflow: TextOverflow.visible, softWrap: false)
                : const SizedBox.shrink(),
          ),
      ]);
    });
  }
}

class _Grid extends CustomPainter {
  _Grid(this.ticks, this.color);

  final List<Tick> ticks;
  final Color color;

  @override
  void paint(Canvas canvas, Size size) {
    final p = Paint()..color = color..strokeWidth = 1;
    for (final t in ticks) {
      final y = size.height * (1 - t.at);
      canvas.drawLine(Offset(0, y), Offset(size.width, y), p);
    }
    canvas.drawLine(Offset(0, size.height), Offset(size.width, size.height), p);
  }

  @override
  bool shouldRepaint(_Grid old) => old.ticks != ticks || old.color != color;
}

Widget _plot(BuildContext context, List<Tick> ticks, Widget marks) {
  final theme = Theme.of(context);
  return SizedBox(
    height: 200,
    child: Row(crossAxisAlignment: CrossAxisAlignment.stretch, children: [
      if (ticks.isNotEmpty)
        SizedBox(
          width: 44,
          child: LayoutBuilder(builder: (context, box) => Stack(children: [
                for (final t in ticks)
                  Positioned(
                    right: 6,
                    top: (box.maxHeight * (1 - t.at) - 7).clamp(0, box.maxHeight - 14),
                    child: Text(t.label, style: theme.textTheme.labelSmall),
                  ),
              ])),
        ),
      Expanded(
        child: CustomPaint(
          painter: _Grid(ticks, theme.colorScheme.outlineVariant),
          child: marks,
        ),
      ),
    ]),
  );
}

/// Vertical columns: side by side per series, or stacked.
class ColumnView extends StatelessWidget {
  const ColumnView(this.block, {super.key, required this.palette, required this.onMark});

  final ChartBlock block;
  final CronosPalette palette;
  final OnMark onMark;

  @override
  Widget build(BuildContext context) {
    final groups = _groupsOf(block);
    final labels = block.labels;
    double at(Group g, int i) => i < g.bars.length ? g.bars[i].value : 0;
    double sum(int i) => groups.fold(0, (s, g) => s + at(g, i));
    final most = [for (var i = 0; i < labels.length; i++) block.stacked ? sum(i) : groups.map((g) => at(g, i)).fold(0.0, math.max)]
        .fold(0.0, math.max);
    final (lo, hi, ticks) = _scale(block, most);
    double share(double v, int i) => block.percent ? (sum(i) == 0 ? 0 : v / sum(i)) : ((v - lo) / (hi - lo)).clamp(0, 1);
    final named = groups.length > 1;

    Widget mark(Group g, int i, {required double height}) => Semantics(
          button: true,
          label: '${labels[i]}${named ? ', ${g.label}' : ''}: ${i < g.bars.length ? g.bars[i].formatted : ''}',
          child: GestureDetector(
            onTap: () => onMark(labels[i], named ? g.label : null),
            child: Container(height: height, color: palette.slot(g.slot)),
          ),
        );

    return Column(children: [
      _plot(context, ticks, LayoutBuilder(builder: (context, box) {
        final h = box.maxHeight;
        return Row(crossAxisAlignment: CrossAxisAlignment.end, children: [
          for (var i = 0; i < labels.length; i++)
            Expanded(
              child: Padding(
                padding: EdgeInsets.symmetric(horizontal: labels.length > 16 ? 1 : 3),
                child: block.stacked
                    ? Column(mainAxisAlignment: MainAxisAlignment.end, children: [
                        for (final g in groups.reversed) mark(g, i, height: h * share(at(g, i), i)),
                      ])
                    : Row(crossAxisAlignment: CrossAxisAlignment.end, children: [
                        for (final g in groups) Expanded(child: mark(g, i, height: h * share(at(g, i), i))),
                      ]),
              ),
            ),
        ]);
      })),
      const SizedBox(height: 6),
      Padding(padding: EdgeInsets.only(left: ticks.isEmpty ? 0 : 44), child: _XLabels(labels)),
      _Legend(groups, palette),
    ]);
  }
}

/// Lines, or areas, one per series; a tap picks the nearest label.
class LineView extends StatelessWidget {
  const LineView(this.block, {super.key, required this.palette, required this.onMark});

  final ChartBlock block;
  final CronosPalette palette;
  final OnMark onMark;

  @override
  Widget build(BuildContext context) {
    final groups = _groupsOf(block);
    final labels = block.labels;
    final values = [for (final g in groups) [for (final b in g.bars) b.value]];
    if (block.stacked) {
      for (var s = 1; s < values.length; s++) {
        for (var i = 0; i < values[s].length && i < values[s - 1].length; i++) {
          values[s][i] += values[s - 1][i];
        }
      }
    }
    final most = values.expand((v) => v).fold(0.0, math.max);
    final (lo, hi, ticks) = _scale(block, most);
    return Column(children: [
      _plot(context, ticks, LayoutBuilder(builder: (context, box) {
        void tap(TapUpDetails d) {
          if (labels.isEmpty) return;
          final step = labels.length > 1 ? box.maxWidth / (labels.length - 1) : box.maxWidth;
          onMark(labels[(d.localPosition.dx / step).round().clamp(0, labels.length - 1)], null);
        }

        return Semantics(
          label: '${block.title}: ${labels.isEmpty ? '' : '${labels.first} to ${labels.last}'}',
          child: GestureDetector(
            onTapUp: tap,
            child: CustomPaint(
              size: Size.infinite,
              painter: _Lines(values, [for (final g in groups) palette.slot(g.slot)], lo, hi, block.chart == 'area'),
            ),
          ),
        );
      })),
      const SizedBox(height: 6),
      Padding(padding: EdgeInsets.only(left: ticks.isEmpty ? 0 : 44), child: _XLabels(labels)),
      _Legend(groups, palette),
    ]);
  }
}

class _Lines extends CustomPainter {
  _Lines(this.values, this.colors, this.lo, this.hi, this.area);

  final List<List<double>> values;
  final List<Color> colors;
  final double lo;
  final double hi;
  final bool area;

  @override
  void paint(Canvas canvas, Size size) {
    Offset at(int i, double v, int n) =>
        Offset(n < 2 ? size.width / 2 : size.width * i / (n - 1), size.height * (1 - ((v - lo) / (hi - lo)).clamp(0, 1)));
    for (var s = values.length - 1; s >= 0; s--) {
      final v = values[s];
      if (v.isEmpty) continue;
      final line = Path()..moveTo(at(0, v[0], v.length).dx, at(0, v[0], v.length).dy);
      for (var i = 1; i < v.length; i++) {
        final p = at(i, v[i], v.length);
        line.lineTo(p.dx, p.dy);
      }
      if (area) {
        final fill = Path.from(line)
          ..lineTo(at(v.length - 1, lo, v.length).dx, size.height)
          ..lineTo(at(0, lo, v.length).dx, size.height)
          ..close();
        canvas.drawPath(fill, Paint()..color = colors[s].withValues(alpha: 0.28));
      }
      canvas.drawPath(line, Paint()
        ..color = colors[s]
        ..style = PaintingStyle.stroke
        ..strokeWidth = 2.2
        ..strokeJoin = StrokeJoin.round);
    }
  }

  @override
  bool shouldRepaint(_Lines old) => true;
}

/// A pie, or a donut with the total in its hole, and a legend of figures.
class PieView extends StatelessWidget {
  const PieView(this.block, {super.key, required this.palette, required this.onMark});

  final ChartBlock block;
  final CronosPalette palette;
  final OnMark onMark;

  @override
  Widget build(BuildContext context) {
    final slices = block.series;
    final total = slices.fold<double>(0, (s, b) => s + b.value);
    final donut = block.chart == 'donut';
    final theme = Theme.of(context);
    void tap(TapUpDetails d, double side) {
      final c = d.localPosition - Offset(side / 2, side / 2);
      if (c.distance > side / 2 || total <= 0) return;
      var turn = (math.atan2(c.dy, c.dx) + math.pi / 2) / (2 * math.pi);
      if (turn < 0) turn += 1;
      var run = 0.0;
      for (final b in slices) {
        run += b.value / total;
        if (turn <= run) return onMark(b.label, null);
      }
    }

    return Column(children: [
      SizedBox(
        height: 180,
        child: LayoutBuilder(builder: (context, box) {
          final side = math.min(box.maxWidth, box.maxHeight);
          return Center(
            child: GestureDetector(
              onTapUp: (d) => tap(d, side),
              child: SizedBox.square(
                dimension: side,
                child: Stack(alignment: Alignment.center, children: [
                  CustomPaint(size: Size.square(side), painter: _Pie([for (final b in slices) b.value], palette, donut)),
                  if (donut && block.totals.isNotEmpty)
                    Text(block.totals.first.formatted, style: theme.textTheme.titleMedium?.copyWith(fontWeight: FontWeight.w700)),
                ]),
              ),
            ),
          );
        }),
      ),
      const SizedBox(height: 10),
      for (var i = 0; i < slices.length; i++)
        InkWell(
          onTap: () => onMark(slices[i].label, null),
          child: Padding(
            padding: const EdgeInsets.symmetric(vertical: 4),
            child: Row(children: [
              Container(width: 10, height: 10, decoration: BoxDecoration(color: palette.slot(i), shape: BoxShape.circle)),
              const SizedBox(width: 8),
              Expanded(child: Text(slices[i].label, style: theme.textTheme.bodySmall)),
              Text(slices[i].formatted, style: theme.textTheme.bodySmall?.copyWith(fontWeight: FontWeight.w600)),
            ]),
          ),
        ),
    ]);
  }
}

class _Pie extends CustomPainter {
  _Pie(this.values, this.palette, this.donut);

  final List<double> values;
  final CronosPalette palette;
  final bool donut;

  @override
  void paint(Canvas canvas, Size size) {
    final total = values.fold<double>(0, (s, v) => s + v);
    if (total <= 0) return;
    final rect = Offset.zero & size;
    var start = -math.pi / 2;
    for (var i = 0; i < values.length; i++) {
      final sweep = 2 * math.pi * values[i] / total;
      final paint = Paint()..color = palette.slot(i);
      if (donut) {
        paint
          ..style = PaintingStyle.stroke
          ..strokeWidth = size.width * 0.16;
        canvas.drawArc(rect.deflate(size.width * 0.08), start, sweep, false, paint);
      } else {
        canvas.drawArc(rect, start, sweep, true, paint);
      }
      start += sweep;
    }
  }

  @override
  bool shouldRepaint(_Pie old) => true;
}
