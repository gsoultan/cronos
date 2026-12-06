// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1

import 'dart:math' as math;

// ignore: deprecated_member_use
import 'package:flutter/material.dart';

import 'model.dart';
import 'palette.dart';

/// A headline figure: the number, how it moved, how far to its goal, and its
/// trend.
class StatView extends StatelessWidget {
  const StatView(this.block, {super.key, required this.palette});

  final StatBlock block;
  final CronosPalette palette;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final delta = block.delta;
    final goal = block.goal;
    return Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
      Text(block.value, style: theme.textTheme.headlineMedium?.copyWith(fontWeight: FontWeight.w700)),
      if (delta != null)
        Padding(
          padding: const EdgeInsets.only(top: 4),
          child: Row(children: [
            Icon(delta.up ? Icons.arrow_upward : Icons.arrow_downward,
                size: 14, color: delta.good ? palette.good : palette.bad, semanticLabel: delta.up ? 'up' : 'down'),
            const SizedBox(width: 2),
            Flexible(
              child: Text(
                '${delta.value}${delta.label == null ? '' : ' ${delta.label}'}',
                style: theme.textTheme.bodySmall?.copyWith(color: delta.good ? palette.good : palette.bad),
              ),
            ),
          ]),
        ),
      if (goal != null) ...[
        const SizedBox(height: 10),
        ClipRRect(
          borderRadius: BorderRadius.circular(4),
          child: LinearProgressIndicator(
            value: goal.share.clamp(0, 1).toDouble(),
            minHeight: 6,
            color: palette.slot(0),
            backgroundColor: theme.colorScheme.surfaceContainerHighest,
            semanticsLabel: '${goal.said} of ${goal.label}',
          ),
        ),
        const SizedBox(height: 4),
        Text('${goal.said} of ${goal.label} (${goal.value})', style: theme.textTheme.bodySmall),
      ],
      if (block.trend.length > 1) ...[
        const SizedBox(height: 10),
        SizedBox(
          height: 32,
          child: CustomPaint(
            size: Size.infinite,
            painter: _Spark([for (final b in block.trend) b.value], palette.slot(0)),
          ),
        ),
      ],
    ]);
  }
}

class _Spark extends CustomPainter {
  _Spark(this.values, this.color);

  final List<double> values;
  final Color color;

  @override
  void paint(Canvas canvas, Size size) {
    final lo = values.reduce(math.min);
    final hi = values.reduce(math.max);
    final span = hi == lo ? 1 : hi - lo;
    final path = Path();
    for (var i = 0; i < values.length; i++) {
      final p = Offset(size.width * i / (values.length - 1), size.height * (1 - (values[i] - lo) / span));
      i == 0 ? path.moveTo(p.dx, p.dy) : path.lineTo(p.dx, p.dy);
    }
    canvas.drawPath(path, Paint()
      ..color = color
      ..style = PaintingStyle.stroke
      ..strokeWidth = 2
      ..strokeJoin = StrokeJoin.round);
  }

  @override
  bool shouldRepaint(_Spark old) => old.values != values || old.color != color;
}

class TextView extends StatelessWidget {
  const TextView(this.block, {super.key});

  final TextBlock block;

  @override
  Widget build(BuildContext context) => Text(block.value, style: Theme.of(context).textTheme.bodyMedium);
}

/// A table, scrolling sideways when it is wider than the screen, with the
/// server's data bars and heatmap shades.
class TableView extends StatelessWidget {
  const TableView(this.block, {super.key, required this.palette});

  final TableBlock block;
  final CronosPalette palette;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final cols = block.columns;
    final shown = block.rows.length;
    return Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
      SingleChildScrollView(
        scrollDirection: Axis.horizontal,
        child: DataTable(
          headingRowHeight: 36,
          dataRowMinHeight: 40,
          dataRowMaxHeight: 48,
          horizontalMargin: 4,
          columnSpacing: 20,
          headingTextStyle: theme.textTheme.labelSmall?.copyWith(color: theme.colorScheme.onSurfaceVariant),
          columns: [for (final c in cols) DataColumn(label: Text(c.label.toUpperCase()), numeric: c.right)],
          rows: [
            for (var r = 0; r < shown; r++)
              DataRow(cells: [
                for (var c = 0; c < cols.length; c++) DataCell(_cell(context, cols[c], r, c < block.rows[r].length ? block.rows[r][c] : '')),
              ]),
          ],
        ),
      ),
      if (block.total != null && block.total! > shown)
        Padding(
          padding: const EdgeInsets.only(top: 8),
          child: Text('Showing $shown of ${block.total}', style: theme.textTheme.bodySmall),
        ),
    ]);
  }

  Widget _cell(BuildContext context, TableColumn col, int row, String text) {
    final shade = col.shades != null && row < col.shades!.length ? col.shades![row] : -1;
    final bar = col.bars != null && row < col.bars!.length ? col.bars![row] : null;
    Widget child = Text(text, textAlign: col.right ? TextAlign.right : TextAlign.left);
    if (bar != null) {
      child = Stack(alignment: Alignment.centerRight, children: [
        Positioned.fill(
          child: FractionallySizedBox(
            alignment: Alignment.centerRight,
            widthFactor: bar.abs().clamp(0, 1).toDouble(),
            child: Container(
              margin: const EdgeInsets.symmetric(vertical: 10),
              color: (bar < 0 ? palette.bad : palette.slot(0)).withValues(alpha: 0.18),
            ),
          ),
        ),
        Padding(padding: const EdgeInsets.only(left: 8), child: child),
      ]);
    }
    if (shade >= 0) {
      final fill = palette.shade(shade);
      child = Container(
        color: fill,
        padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 4),
        child: DefaultTextStyle.merge(
          style: TextStyle(color: fill.computeLuminance() < 0.4 ? Colors.white : Colors.black),
          child: child,
        ),
      );
    }
    return child;
  }
}
