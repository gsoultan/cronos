// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1

import 'filter.dart';

/// What a [CronosController] drives: the report, drawn natively or on the
/// web. Declared here, by the one that uses it.
abstract interface class ReportDriver {
  CronosFilters get filters;
  Future<void> setFilters(CronosFilters filters);
  Future<void> reload();
}

/// Drives a [CronosReport] from outside it: filters from the app's own
/// controls, and a reload. Works the same whichever renderer draws it.
class CronosController {
  ReportDriver? _driver;
  CronosFilters _pending = const {};

  /// The filters the report is under now, including any a reader set by
  /// tapping a chart.
  CronosFilters get filters => _driver?.filters ?? _pending;

  /// Applies filters. The report reloads under them.
  Future<void> setFilters(CronosFilters filters) async {
    _pending = Map.of(filters);
    await _driver?.setFilters(filters);
  }

  /// Opens the report again with a fresh token.
  Future<void> reload() async => _driver?.reload();

  /// For the widget that draws the report.
  void attach(ReportDriver? driver) => _driver = driver;
}
