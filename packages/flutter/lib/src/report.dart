// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1

import 'package:flutter/widgets.dart';
import 'package:webview_flutter/webview_flutter.dart';

import 'controller.dart';
import 'events.dart';
import 'filter.dart';
import 'frame_session.dart';
import 'states.dart';
import 'token.dart';

/// A cronos report, drawn by the embed element in a WebView.
///
/// ```dart
/// CronosReport(
///   endpoint: Uri.parse('https://reports.acme.com'),
///   report: 'billing-summary',
///   tokenProvider: () => api.reportToken(),
/// )
/// ```
///
/// The WebView opens `<endpoint>/v1/embed/frame`, which cronosd serves, and
/// nothing else: a link inside the report goes to [onOpenLink] rather than
/// replacing the report. In a scrolling parent it takes the report's own
/// height; given a bounded height it fills it and scrolls inside.
class CronosReport extends StatefulWidget {
  const CronosReport({
    super.key,
    required this.endpoint,
    required this.report,
    required this.tokenProvider,
    this.filters = const {},
    this.showFilterBar = true,
    this.controller,
    this.onLoad,
    this.onError,
    this.onFilter,
    this.onOpenLink,
    this.loadingBuilder,
    this.errorBuilder,
  });

  /// The cronos server, e.g. `https://reports.acme.com`.
  final Uri endpoint;

  /// The report's name, which the token must also name.
  final String report;
  final CronosTokenProvider tokenProvider;

  /// The filters the report opens under.
  final CronosFilters filters;

  /// False for an app that draws its own filter controls and drives them
  /// through [controller].
  final bool showFilterBar;
  final CronosController? controller;

  final VoidCallback? onLoad;
  final ValueChanged<CronosError>? onError;
  final ValueChanged<CronosFilterEvent>? onFilter;

  /// A link the reader followed inside the report, such as a map's credits.
  final ValueChanged<Uri>? onOpenLink;

  final WidgetBuilder? loadingBuilder;
  final Widget Function(BuildContext context, CronosError error, VoidCallback retry)? errorBuilder;

  @override
  State<CronosReport> createState() => _CronosReportState();
}

class _CronosReportState extends State<CronosReport> implements FrameHost {
  late final WebViewController _web;
  FrameSession? _session;
  bool _loaded = false;
  CronosError? _error;
  double? _height;

  Uri get _frame => widget.endpoint.resolve('/v1/embed/frame');

  @override
  void initState() {
    super.initState();
    _web = WebViewController()
      ..setJavaScriptMode(JavaScriptMode.unrestricted)
      ..setBackgroundColor(const Color(0x00000000))
      ..addJavaScriptChannel('CronosHost', onMessageReceived: (m) => _session?.handle(m.message))
      ..setNavigationDelegate(NavigationDelegate(onNavigationRequest: _navigate));
    _start();
  }

  void _start() {
    _session?.dispose();
    final session = FrameSession(
      host: this,
      report: widget.report,
      tokenProvider: widget.tokenProvider,
      filters: widget.filters,
      controls: widget.showFilterBar ? null : 'none',
      onLoad: () {
        _set(() {
          _loaded = true;
          _error = null;
        });
        widget.onLoad?.call();
      },
      onError: (e) {
        // A renewal that failed behind a report still on screen is the app's
        // to hear about; the reader keeps the report until the token ends.
        if (e.fromServer || !_loaded) _set(() => _error = e);
        widget.onError?.call(e);
      },
      onFilter: widget.onFilter,
      onHeight: (h) => _set(() => _height = h),
    );
    _session = session;
    widget.controller?.attach(session);
    _web.loadRequest(_frame);
  }

  /* Only the frame page itself. Anything else would replace the report with
     somebody's web page inside the app, with no way back. */
  NavigationDecision _navigate(NavigationRequest request) {
    final to = Uri.tryParse(request.url);
    if (to != null && to.origin == _frame.origin && to.path == _frame.path) {
      return NavigationDecision.navigate;
    }
    if (to != null) widget.onOpenLink?.call(to);
    return NavigationDecision.prevent;
  }

  @override
  Future<void> runJavaScript(String source) => _web.runJavaScript(source);

  void _set(VoidCallback change) {
    if (mounted) setState(change);
  }

  void _retry() {
    _set(() {
      _loaded = false;
      _error = null;
    });
    _session?.reload();
  }

  @override
  void didUpdateWidget(CronosReport old) {
    super.didUpdateWidget(old);
    if (old.endpoint != widget.endpoint || old.report != widget.report ||
        old.showFilterBar != widget.showFilterBar) {
      _set(() {
        _loaded = false;
        _error = null;
        _height = null;
      });
      _start();
    } else if (!_sameFilters(old.filters, widget.filters)) {
      _session?.setFilters(widget.filters);
    }
    if (old.controller != widget.controller) {
      old.controller?.attach(null);
      widget.controller?.attach(_session);
    }
  }

  @override
  void dispose() {
    widget.controller?.attach(null);
    _session?.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final error = _error;
    final view = Stack(children: [
      Positioned.fill(child: WebViewWidget(controller: _web)),
      if (error != null)
        Positioned.fill(child: (widget.errorBuilder ?? defaultError)(context, error, _retry))
      else if (!_loaded)
        Positioned.fill(child: (widget.loadingBuilder ?? defaultLoading)(context)),
    ]);
    return LayoutBuilder(builder: (context, box) {
      if (box.hasBoundedHeight) return view;
      return SizedBox(height: _loaded ? (_height ?? 480) : 480, child: view);
    });
  }
}

bool _sameFilters(CronosFilters a, CronosFilters b) =>
    a.length == b.length && a.entries.every((e) => b[e.key] == e.value);
