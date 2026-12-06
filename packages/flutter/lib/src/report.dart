// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1

import 'package:flutter/widgets.dart';

import 'controller.dart';
import 'events.dart';
import 'filter.dart';
import 'native/native_report.dart';
import 'native/palette.dart';
import 'token.dart';
import 'web_report.dart';

/// How a [CronosReport] is drawn.
enum CronosRenderer {
  /// Native when every block of the report is one Flutter draws in full, the
  /// web otherwise. The default: an app gets native where it can and never a
  /// missing chart.
  auto,

  /// Drawn by Flutter: stat tiles, text, tables, and bar, column, line, area,
  /// pie and donut charts. In the app's theme, with no WebView. Any other
  /// block shows a notice in its place.
  native,

  /// The web element in a WebView. Every chart and map exactly as on the web.
  web,
}

/// A cronos report in a Flutter app.
///
/// ```dart
/// CronosReport(
///   endpoint: Uri.parse('https://reports.acme.com'),
///   report: 'billing-summary',
///   tokenProvider: () => api.reportToken(),
/// )
/// ```
///
/// The app's backend signs the token, exactly as for a web page; the widget
/// asks [tokenProvider] for one to open the report and again before it runs
/// out. In a scrolling parent the report takes its own height; given a bounded
/// height it fills it and scrolls inside.
class CronosReport extends StatefulWidget {
  const CronosReport({
    super.key,
    required this.endpoint,
    required this.report,
    required this.tokenProvider,
    this.renderer = CronosRenderer.auto,
    this.filters = const {},
    this.showFilterBar = true,
    this.palette = const CronosPalette(),
    this.controller,
    this.onLoad,
    this.onError,
    this.onFilter,
    this.onRenderer,
    this.onOpenLink,
    this.loadingBuilder,
    this.errorBuilder,
  });

  /// The cronos server, e.g. `https://reports.acme.com`.
  final Uri endpoint;

  /// The report's name, which the token must also name.
  final String report;
  final CronosTokenProvider tokenProvider;
  final CronosRenderer renderer;

  /// The filters the report opens under.
  final CronosFilters filters;

  /// False for an app that draws its own filter controls and drives them
  /// through [controller].
  final bool showFilterBar;

  /// Chart colours when drawn natively. The web renderer uses the server's.
  final CronosPalette palette;
  final CronosController? controller;

  final VoidCallback? onLoad;
  final ValueChanged<CronosError>? onError;

  /// A reader tapped a chart and the report filtered itself to it.
  final ValueChanged<CronosFilterEvent>? onFilter;

  /// Which renderer drew the report: in auto mode, what it chose.
  final ValueChanged<CronosRenderer>? onRenderer;

  /// A link the reader followed inside a web-drawn report, such as a map's
  /// credits.
  final ValueChanged<Uri>? onOpenLink;

  final WidgetBuilder? loadingBuilder;
  final Widget Function(BuildContext context, CronosError error, VoidCallback retry)? errorBuilder;

  @override
  State<CronosReport> createState() => _CronosReportState();
}

class _CronosReportState extends State<CronosReport> {
  /// Auto mode found a block it cannot draw natively, for this report.
  String? _onWeb;

  @override
  void didUpdateWidget(CronosReport old) {
    super.didUpdateWidget(old);
    if (old.report != widget.report || old.endpoint != widget.endpoint || old.renderer != widget.renderer) {
      _onWeb = null;
    }
  }

  CronosRenderer get _drawing => switch (widget.renderer) {
        CronosRenderer.auto => _onWeb == widget.report ? CronosRenderer.web : CronosRenderer.native,
        final r => r,
      };

  @override
  Widget build(BuildContext context) {
    final drawing = _drawing;
    if (drawing == CronosRenderer.web) {
      return WebReport(
        key: const ValueKey('web'),
        endpoint: widget.endpoint,
        report: widget.report,
        tokenProvider: widget.tokenProvider,
        filters: widget.controller?.filters ?? widget.filters,
        showFilterBar: widget.showFilterBar,
        controller: widget.controller,
        onLoad: () {
          widget.onRenderer?.call(CronosRenderer.web);
          widget.onLoad?.call();
        },
        onError: widget.onError,
        onFilter: widget.onFilter,
        onOpenLink: widget.onOpenLink,
        loadingBuilder: widget.loadingBuilder,
        errorBuilder: widget.errorBuilder,
      );
    }
    return NativeReport(
      key: const ValueKey('native'),
      endpoint: widget.endpoint,
      report: widget.report,
      tokenProvider: widget.tokenProvider,
      filters: widget.filters,
      showFilterBar: widget.showFilterBar,
      palette: widget.palette,
      controller: widget.controller,
      fallBack: widget.renderer == CronosRenderer.auto ? () => setState(() => _onWeb = widget.report) : null,
      onLoad: () {
        widget.onRenderer?.call(CronosRenderer.native);
        widget.onLoad?.call();
      },
      onError: widget.onError,
      onFilter: widget.onFilter,
      loadingBuilder: widget.loadingBuilder,
      errorBuilder: widget.errorBuilder,
    );
  }
}
