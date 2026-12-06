// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1

// ignore: deprecated_member_use
import 'package:flutter/material.dart';

import '../filter.dart';
import 'model.dart';

/// The report's filters as a bottom sheet, setting the same values the web
/// element's filter bar does. Answers the filters to apply, or null.
Future<CronosFilters?> showFilterSheet(BuildContext context, List<FilterDef> defs, CronosFilters now) =>
    showModalBottomSheet<CronosFilters>(
      context: context,
      isScrollControlled: true,
      showDragHandle: true,
      builder: (context) => _FilterSheet(defs, now),
    );

class _FilterSheet extends StatefulWidget {
  const _FilterSheet(this.defs, this.now);

  final List<FilterDef> defs;
  final CronosFilters now;

  @override
  State<_FilterSheet> createState() => _FilterSheetState();
}

class _FilterSheetState extends State<_FilterSheet> {
  late final CronosFilters _next = Map.of(widget.now);

  void _set(String name, CronosFilter? value) => setState(() => value == null ? _next.remove(name) : _next[name] = value);

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    return SafeArea(
      child: Padding(
        padding: EdgeInsets.fromLTRB(20, 0, 20, 16 + MediaQuery.viewInsetsOf(context).bottom),
        child: SingleChildScrollView(
          child: Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [
            Text('Filters', style: theme.textTheme.titleLarge),
            const SizedBox(height: 8),
            for (final d in widget.defs) ...[
              const SizedBox(height: 12),
              Text(d.label, style: theme.textTheme.titleSmall),
              const SizedBox(height: 6),
              _control(d),
            ],
            const SizedBox(height: 20),
            Row(children: [
              TextButton(onPressed: () => setState(_next.clear), child: const Text('Clear all')),
              const Spacer(),
              FilledButton(onPressed: () => Navigator.pop(context, _next), child: const Text('Apply')),
            ]),
          ]),
        ),
      ),
    );
  }

  Widget _control(FilterDef d) {
    final now = _next[d.name];
    switch (d.type) {
      case 'enum':
        final picked = now?.values.map((v) => '$v').toSet() ?? {};
        return Wrap(spacing: 8, runSpacing: 4, children: [
          for (final v in d.values)
            FilterChip(
              label: Text(v),
              selected: picked.contains(v),
              onSelected: (on) {
                final next = {...picked}..removeWhere((p) => p == v);
                if (on) next.add(v);
                _set(d.name, next.isEmpty ? null : CronosFilter('in', [for (final x in d.values) if (next.contains(x)) x]));
              },
            ),
        ]);
      case 'date':
        final text = now == null ? 'Any time' : now.values.join(' – ');
        return OutlinedButton.icon(
          icon: const Icon(Icons.date_range),
          label: Text(text),
          onPressed: () async {
            final range = await showDateRangePicker(
              context: context,
              firstDate: DateTime(2000),
              lastDate: DateTime(2100),
              initialDateRange: _range(now),
            );
            if (range == null) return;
            String day(DateTime d) => d.toIso8601String().substring(0, 10);
            _set(d.name, CronosFilter('between', [day(range.start), day(range.end)]));
          },
        );
      case 'bool':
        final v = now?.values.firstOrNull;
        return SegmentedButton<String>(
          segments: const [
            ButtonSegment(value: 'any', label: Text('Any')),
            ButtonSegment(value: 'true', label: Text('Yes')),
            ButtonSegment(value: 'false', label: Text('No')),
          ],
          selected: {v == null ? 'any' : '$v'},
          onSelectionChanged: (s) => _set(d.name, s.first == 'any' ? null : CronosFilter('eq', [s.first == 'true'])),
        );
      default:
        return TextFormField(
          initialValue: now?.values.firstOrNull?.toString() ?? '',
          keyboardType: d.type == 'number' ? TextInputType.number : TextInputType.text,
          decoration: InputDecoration(hintText: d.type == 'number' ? 'Equal to' : 'Contains', border: const OutlineInputBorder()),
          onChanged: (t) => _set(
            d.name,
            t.trim().isEmpty
                ? null
                : d.type == 'number'
                    ? CronosFilter('eq', [num.tryParse(t.trim()) ?? t.trim()])
                    : CronosFilter('contains', [t.trim()]),
          ),
        );
    }
  }

  DateTimeRange? _range(CronosFilter? f) {
    if (f == null || f.op != 'between' || f.values.length != 2) return null;
    final a = DateTime.tryParse('${f.values[0]}');
    final b = DateTime.tryParse('${f.values[1]}');
    return a == null || b == null || b.isBefore(a) ? null : DateTimeRange(start: a, end: b);
  }
}

/// A filter's value in a few words, for its chip.
String describe(CronosFilter f) => switch (f.op) {
      'between' => f.values.join(' – '),
      'gte' => 'from ${f.values.first}',
      'lte' => 'to ${f.values.first}',
      'contains' => '“${f.values.first}”',
      _ => f.values.length > 2 ? '${f.values.take(2).join(', ')} +${f.values.length - 2}' : f.values.join(', '),
    };
