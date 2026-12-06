// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1

import 'filter.dart';

/// A reader clicked a mark or a region and the report filtered itself to it,
/// or cleared that filter (`value` null). `filters` is every filter now set.
class CronosFilterEvent {
  const CronosFilterEvent(this.name, this.value, this.filters);

  final String name;
  final CronosFilter? value;
  final CronosFilters filters;

  @override
  String toString() => 'CronosFilterEvent($name = $value)';
}

/// Why a report could not be shown, in words a reader can be shown.
class CronosError {
  const CronosError(this.message, {this.fromServer = true});

  final String message;

  /// False when the app's own token provider failed, rather than cronos.
  final bool fromServer;

  @override
  String toString() => 'CronosError($message)';
}
