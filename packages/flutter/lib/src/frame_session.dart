// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1

import 'dart:async';
import 'dart:convert';

import 'controller.dart';
import 'events.dart';
import 'filter.dart';
import 'token.dart';

/// Where the session's JavaScript runs: a WebView in the app, a browser
/// driven over DevTools in the live check. Declared here, by the one that
/// needs it.
abstract interface class FrameHost {
  Future<void> runJavaScript(String source);
}

/// One report open in cronosd's `/v1/embed/frame` page, from the app's side.
///
/// Plain Dart with no widget in it, so that the protocol — what the page is
/// told, what it says back, when the token is renewed — is the same code under
/// a unit test, in the live check against a real cronosd, and in the app.
///
/// The token goes to the page as an argument to `cronosFrame.open` and
/// `cronosFrame.setToken`, never in a URL, where it would sit in the
/// WebView's history and the server's logs. Every value crosses as JSON,
/// which is a JavaScript literal, so nothing the app passes is ever code.
class FrameSession implements ReportDriver {
  FrameSession({
    required this.host,
    required this.report,
    required this.tokenProvider,
    CronosFilters filters = const {},
    this.controls,
    this.renewBefore = const Duration(minutes: 1),
    this.onLoad,
    this.onError,
    this.onFilter,
    this.onHeight,
  }) : _filters = Map.of(filters);

  final FrameHost host;
  final String report;
  final CronosTokenProvider tokenProvider;

  /// `none` hides the report's own filter bar, for an app that draws its own.
  final String? controls;

  /// How long before a token expires to fetch the next one.
  final Duration renewBefore;

  final void Function()? onLoad;
  final void Function(CronosError error)? onError;
  final void Function(CronosFilterEvent event)? onFilter;
  final void Function(double height)? onHeight;

  CronosFilters _filters;
  bool _ready = false;
  bool _disposed = false;
  Timer? _renewal;

  /// The filters the report is under now, including any a reader set.
  @override
  CronosFilters get filters => Map.unmodifiable(_filters);

  /// A message the page posted on the `CronosHost` channel.
  Future<void> handle(String message) async {
    if (_disposed) return;
    final Object? decoded;
    try {
      decoded = jsonDecode(message);
    } on FormatException {
      return;
    }
    if (decoded is! Map) return;
    switch (decoded['type']) {
      case 'ready':
        _ready = true;
        await open();
      case 'load':
        onLoad?.call();
      case 'error':
        onError?.call(CronosError('${decoded['message'] ?? 'The report could not be loaded.'}'));
      case 'filter':
        _filters = filtersFromJson(decoded['filters']);
        final value = decoded['value'];
        onFilter?.call(CronosFilterEvent(
          '${decoded['name']}',
          value is Map ? CronosFilter.fromJson(Map<String, Object?>.from(value)) : null,
          filters,
        ));
      case 'height':
        final h = decoded['height'];
        if (h is num && h > 0) onHeight?.call(h.toDouble());
    }
  }

  /// Fetches a token and opens the report. Called when the page says it is
  /// ready, and again to retry after an error.
  Future<void> open() async {
    if (!_ready || _disposed) return;
    final token = await _token();
    if (token == null || _disposed) return;
    await _call('open', {
      'report': report,
      'token': token.value,
      'filters': filtersToJson(_filters),
      if (controls != null) 'controls': controls,
    });
    _schedule(token);
  }

  /// Applies filters; the report reloads under them.
  @override
  Future<void> setFilters(CronosFilters filters) async {
    _filters = Map.of(filters);
    if (_ready) await _call('setFilters', filtersToJson(_filters));
  }

  /// Opens the report again with a fresh token: the retry after an error.
  @override
  Future<void> reload() => open();

  void dispose() {
    _disposed = true;
    _renewal?.cancel();
  }

  Future<CronosToken?> _token() async {
    try {
      return await tokenProvider();
    } on Object catch (e) {
      onError?.call(CronosError('Could not get a token to open the report: $e', fromServer: false));
      return null;
    }
  }

  /* Renewed ahead of expiry rather than on a refusal: a refused request is a
     reader looking at an error, and the element reloads on a new token either
     way. Never sooner than five seconds, so a provider handing out tokens that
     are already nearly spent cannot turn this into a loop against the app's
     backend. */
  void _schedule(CronosToken token) {
    _renewal?.cancel();
    var wait = token.expiresAt.difference(DateTime.now()) - renewBefore;
    if (wait < const Duration(seconds: 5)) wait = const Duration(seconds: 5);
    _renewal = Timer(wait, _renew);
  }

  Future<void> _renew() async {
    if (_disposed) return;
    final token = await _token();
    if (_disposed) return;
    if (token == null) {
      // The one in hand still works until it expires; try again shortly.
      _renewal = Timer(const Duration(seconds: 30), _renew);
      return;
    }
    await _call('setToken', token.value);
    _schedule(token);
  }

  Future<void> _call(String method, Object? argument) =>
      host.runJavaScript('window.cronosFrame.$method(${jsonEncode(argument)})');
}
