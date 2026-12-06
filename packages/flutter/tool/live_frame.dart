// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1

/*
FrameSession against a real cronosd, run by scripts/live-flutter.sh.

A WebView is a browser with a bridge: the app runs JavaScript in the page and
the page posts strings to a channel the app named. Here Chrome, driven over
the DevTools protocol, is the WebView: Runtime.evaluate is runJavaScript, and
a binding stands in for the CronosHost channel. The session is the package's
own — the code CronosReport runs — so what is checked is the protocol the app
speaks, against the page and element cronosd serves.
*/

import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:cronos_flutter/src/frame_session.dart';
import 'package:cronos_flutter/src/token.dart';

Future<void> main() async {
  final api = Platform.environment['CRONOS_BASE']!;
  final tokens = [Platform.environment['CRONOS_TOKEN']!, Platform.environment['CRONOS_TOKEN_C2']!];
  final chrome = await Process.start(Platform.environment['CHROMIUM_PATH'] ?? 'google-chrome', [
    '--headless=new', '--no-sandbox', '--remote-debugging-port=9333', '--window-size=390,844', 'about:blank',
  ]);
  // Drained, because an unread pipe fills and Chrome stalls writing its log
  // before it opens the DevTools port. Kept, to say why when it never does.
  final log = <String>[];
  chrome.stdout.transform(utf8.decoder).listen((_) {});
  chrome.stderr.transform(utf8.decoder).listen((s) => log.add(s));
  var fails = 0;
  void ok(String name, bool cond) {
    stdout.writeln('  ${cond ? 'ok  ' : 'FAIL'} $name');
    if (!cond) fails++;
  }

  try {
    final page = await _Cdp.connect(9333).catchError((Object e) {
      stderr.writeln(log.join());
      throw e;
    });
    final heard = <String>[];
    final errors = <String>[];
    var asked = 0;
    final session = FrameSession(
      host: page,
      report: 'billing-summary',
      // The first token lives long enough to open the report and no longer,
      // so the session has to renew it — with the second customer's, which
      // makes the renewal visible on screen.
      renewBefore: const Duration(seconds: 55),
      tokenProvider: () async => CronosToken(tokens[asked++ % 2], DateTime.now().add(const Duration(seconds: 60))),
      onLoad: () => heard.add('load'),
      onError: (e) => errors.add(e.message),
      onHeight: (_) => heard.add('height'),
    );
    page.messages.listen(session.handle);
    await page.navigate('$api/v1/embed/frame');

    await page.until(() => heard.contains('load'));
    ok('the session opens the report when the page is ready', heard.contains('load'));
    ok('the report shows the first customer\'s total (60,171.25)', (await page.text()).contains('60,171.25'));
    ok('the app hears the content height', heard.contains('height'));
    ok('the URL never carries the token', !(await page.eval('location.href')).toString().contains('v1.'));

    await page.until(() async => (await page.text()).contains('78,950.25'), seconds: 20);
    final after = await page.text();
    ok('the token is renewed before it expires, without the app asking (asked $asked times)', asked >= 2);
    ok('the renewed token is in force: the other customer\'s total (78,950.25)', after.contains('78,950.25'));
    ok('and not the first customer\'s', !after.contains('60,171.25'));

    final loads = heard.where((h) => h == 'load').length;
    await session.setFilters({});
    await page.until(() => heard.where((h) => h == 'load').length > loads);
    ok('setFilters reloads the report', heard.where((h) => h == 'load').length > loads);

    await page.eval("window.cronosFrame.setToken('v1.bm9wZQ.bm9wZQ')");
    await page.until(() => errors.isNotEmpty);
    ok('a refused token reaches the app in the server\'s words',
        errors.isNotEmpty && errors.first.contains('no longer valid'));

    final shots = Platform.environment['LIVE_SHOTS'];
    if (shots != null) {
      await session.reload();
      await page.until(() async => (await page.text()).contains('Total billed'));
      await File('$shots/flutter-session.png').writeAsBytes(await page.screenshot());
    }
    session.dispose();
    await page.close();
  } finally {
    chrome.kill();
  }
  stdout.writeln(fails > 0 ? '\n$fails failed' : '\nall passed');
  exit(fails > 0 ? 1 : 0);
}

/// One Chrome tab over the DevTools protocol, as much of it as a WebView is.
class _Cdp implements FrameHost {
  _Cdp(this._ws) {
    _ws.listen((raw) {
      final m = jsonDecode(raw as String) as Map<String, Object?>;
      if (m['id'] case final int id) {
        _pending.remove(id)?.complete(m);
      } else if (m['method'] == 'Runtime.bindingCalled') {
        _messages.add((m['params']! as Map)['payload'] as String);
      }
    });
  }

  final WebSocket _ws;
  final _pending = <int, Completer<Map<String, Object?>>>{};
  final _messages = StreamController<String>.broadcast();
  var _next = 0;

  Stream<String> get messages => _messages.stream;

  static Future<_Cdp> connect(int port) async {
    final client = HttpClient();
    Object? last;
    for (var i = 0; i < 150; i++) {
      try {
        final req = await client.getUrl(Uri.parse('http://127.0.0.1:$port/json/list'));
        final body = await (await req.close()).transform(utf8.decoder).join();
        final target = (jsonDecode(body) as List).cast<Map>().firstWhere((t) => t['type'] == 'page');
        final cdp = _Cdp(await WebSocket.connect(target['webSocketDebuggerUrl'] as String));
        await cdp._send('Page.enable');
        await cdp._send('Runtime.enable');
        await cdp._send('Runtime.addBinding', {'name': '__cronosHost'});
        await cdp._send('Page.addScriptToEvaluateOnNewDocument',
            {'source': 'window.CronosHost = { postMessage: (m) => window.__cronosHost(m) }'});
        return cdp;
      } on Object catch (e) {
        last = e;
        await Future<void>.delayed(const Duration(milliseconds: 200));
      }
    }
    throw StateError('Chrome did not open its DevTools port in 30 s: $last');
  }

  Future<Map<String, Object?>> _send(String method, [Map<String, Object?> params = const {}]) {
    final id = ++_next;
    final done = Completer<Map<String, Object?>>();
    _pending[id] = done;
    _ws.add(jsonEncode({'id': id, 'method': method, 'params': params}));
    return done.future;
  }

  Future<void> navigate(String url) => _send('Page.navigate', {'url': url});

  @override
  Future<void> runJavaScript(String source) => eval(source);

  Future<Object?> eval(String expression) async {
    final r = await _send('Runtime.evaluate', {'expression': expression, 'returnByValue': true});
    return ((r['result'] as Map?)?['result'] as Map?)?['value'];
  }

  Future<String> text() async =>
      '${await eval("document.querySelector('cronos-report')?.shadowRoot?.textContent ?? ''")}';

  Future<List<int>> screenshot() async {
    final r = await _send('Page.captureScreenshot', {'captureBeyondViewport': true});
    return base64Decode((r['result']! as Map)['data'] as String);
  }

  Future<void> until(FutureOr<bool> Function() done, {int seconds = 15}) async {
    final end = DateTime.now().add(Duration(seconds: seconds));
    while (!await done() && DateTime.now().isBefore(end)) {
      await Future<void>.delayed(const Duration(milliseconds: 200));
    }
  }

  Future<void> close() => _ws.close();
}
