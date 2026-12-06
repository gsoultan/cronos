// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1

// ignore: deprecated_member_use
import 'package:flutter/material.dart';

import 'model.dart';

/// The card every block sits in: its title, its content, and the note a block
/// carries when a report filter does not reach its data.
class Panel extends StatelessWidget {
  const Panel({super.key, required this.title, required this.child, this.ignored = const [], this.filters = const []});

  final String title;
  final Widget child;
  final List<String> ignored;
  final List<FilterDef> filters;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final note = unaffected(ignored, filters);
    return Card(
      margin: EdgeInsets.zero,
      elevation: 0,
      color: theme.colorScheme.surfaceContainerLowest,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(14),
        side: BorderSide(color: theme.colorScheme.outlineVariant),
      ),
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [
          if (title.isNotEmpty)
            Padding(
              padding: const EdgeInsets.only(bottom: 12),
              child: Semantics(header: true, child: Text(title, style: theme.textTheme.titleSmall)),
            ),
          child,
          if (note != null)
            Padding(
              padding: const EdgeInsets.only(top: 10),
              child: Text(note, style: theme.textTheme.bodySmall?.copyWith(color: theme.colorScheme.onSurfaceVariant)),
            ),
        ]),
      ),
    );
  }
}

/// "Not affected by Region and Channel", as the web element words it.
String? unaffected(List<String> ignored, List<FilterDef> filters) {
  if (ignored.isEmpty) return null;
  final labels = [
    for (final name in ignored) filters.where((f) => f.name == name).map((f) => f.label).firstOrNull ?? name,
  ];
  final list = labels.length == 1
      ? labels.first
      : '${labels.sublist(0, labels.length - 1).join(', ')} and ${labels.last}';
  return 'Not affected by $list';
}
