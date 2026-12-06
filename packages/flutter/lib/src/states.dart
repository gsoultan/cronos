// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1

/* Material, for the default states only: an app's own builders replace them.
   Still the import every supported Flutter release has. */
// ignore: deprecated_member_use
import 'package:flutter/material.dart';

import 'events.dart';

/// Shown until the report's first load: a quiet placeholder in the app's own
/// theme, so the area does not flash white in a dark app.
Widget defaultLoading(BuildContext context) {
  final scheme = Theme.of(context).colorScheme;
  return ColoredBox(
    color: scheme.surface,
    child: Center(
      child: Semantics(
        label: 'Loading report',
        child: CircularProgressIndicator(color: scheme.primary),
      ),
    ),
  );
}

/// Shown when the report could not load, with the reason and a retry.
Widget defaultError(BuildContext context, CronosError error, VoidCallback retry) {
  final theme = Theme.of(context);
  return ColoredBox(
    color: theme.colorScheme.surface,
    child: Center(
      child: Padding(
        padding: const EdgeInsets.all(24),
        child: Column(mainAxisSize: MainAxisSize.min, children: [
          Icon(Icons.error_outline, size: 36, color: theme.colorScheme.error),
          const SizedBox(height: 12),
          Text("This report couldn't load", style: theme.textTheme.titleMedium),
          const SizedBox(height: 8),
          Text(error.message, textAlign: TextAlign.center, style: theme.textTheme.bodyMedium),
          const SizedBox(height: 16),
          FilledButton(onPressed: retry, child: const Text('Try again')),
        ]),
      ),
    ),
  );
}
