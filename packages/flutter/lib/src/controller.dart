// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1

import 'filter.dart';
import 'frame_session.dart';

/// Drives a [CronosReport] from outside it: filters from the app's own
/// controls, and a reload.
class CronosController {
  FrameSession? _session;
  CronosFilters _pending = const {};

  /// The filters the report is under now, including any a reader set by
  /// clicking a chart.
  CronosFilters get filters => _session?.filters ?? _pending;

  /// Applies filters. The report reloads under them.
  Future<void> setFilters(CronosFilters filters) async {
    _pending = Map.of(filters);
    await _session?.setFilters(filters);
  }

  /// Opens the report again with a fresh token.
  Future<void> reload() async => _session?.reload();

  /// For the widget that owns the session.
  void attach(FrameSession? session) => _session = session;
}
