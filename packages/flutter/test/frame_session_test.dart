// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1

import 'dart:convert';

import 'package:cronos_flutter/cronos_flutter.dart';
import 'package:fake_async/fake_async.dart';
import 'package:flutter_test/flutter_test.dart';

/// Records what the session asked the page to do.
class _Page implements FrameHost {
  final calls = <String>[];

  @override
  Future<void> runJavaScript(String source) async => calls.add(source);
}

/// The argument of the last call to `cronosFrame.<method>`, decoded.
Object? _arg(_Page page, String method) {
  final prefix = 'window.cronosFrame.$method(';
  final call = page.calls.lastWhere((c) => c.startsWith(prefix));
  return jsonDecode(call.substring(prefix.length, call.length - 1));
}

String _msg(Map<String, Object?> m) => jsonEncode(m);

void main() {
  test('opens the report once the page is ready, with the token as data', () async {
    final page = _Page();
    final session = FrameSession(
      host: page,
      report: 'billing-summary',
      tokenProvider: () async => CronosToken('v1.a.b', DateTime.now().add(const Duration(minutes: 15))),
      filters: {'region': const CronosFilter('in', ['Europe'])},
    );
    await session.setFilters(session.filters); // before ready: nothing to tell
    expect(page.calls, isEmpty);

    await session.handle(_msg({'type': 'ready'}));
    expect(_arg(page, 'open'), {
      'report': 'billing-summary',
      'token': 'v1.a.b',
      'filters': {'region': {'op': 'in', 'values': ['Europe']}},
    });
    session.dispose();
  });

  // A token, a report name or a filter value holding quotes must arrive as
  // that string, never as code the page runs.
  test('values that look like code stay strings', () async {
    final page = _Page();
    const hostile = "x'); alert(1); ('";
    final session = FrameSession(
      host: page,
      report: hostile,
      tokenProvider: () async => CronosToken('"}); alert(2); ({"', DateTime.now().add(const Duration(hours: 1))),
    );
    await session.handle(_msg({'type': 'ready'}));
    final arg = _arg(page, 'open') as Map;
    expect(arg['report'], hostile);
    expect(arg['token'], '"}); alert(2); ({"');
    session.dispose();
  });

  test('renews the token before it expires, and again after that', () {
    fakeAsync((time) {
      final page = _Page();
      var n = 0;
      final session = FrameSession(
        host: page,
        report: 'r',
        renewBefore: const Duration(minutes: 1),
        tokenProvider: () async => CronosToken('t${++n}', DateTime.now().add(const Duration(minutes: 10))),
      );
      session.handle(_msg({'type': 'ready'}));
      time.flushMicrotasks();
      expect(n, 1);

      time.elapse(const Duration(minutes: 8, seconds: 59));
      expect(page.calls.where((c) => c.contains('setToken')), isEmpty);
      time.elapse(const Duration(seconds: 2));
      expect(_arg(page, 'setToken'), 't2');
      time.elapse(const Duration(minutes: 9));
      expect(_arg(page, 'setToken'), 't3');
      session.dispose();
      time.elapse(const Duration(hours: 1));
      expect(n, 3, reason: 'a disposed session asks for nothing more');
    });
  });

  test('a provider that hands out spent tokens does not loop', () {
    fakeAsync((time) {
      var n = 0;
      final session = FrameSession(
        host: _Page(),
        report: 'r',
        tokenProvider: () async => CronosToken('t${++n}', DateTime.now()),
      );
      session.handle(_msg({'type': 'ready'}));
      time.elapse(const Duration(seconds: 30));
      expect(n, lessThanOrEqualTo(7));
      session.dispose();
    });
  });

  test('a provider that fails is the app\'s error, and renewal retries', () {
    fakeAsync((time) {
      final errors = <CronosError>[];
      var fail = false;
      var n = 0;
      final session = FrameSession(
        host: _Page(),
        report: 'r',
        onError: errors.add,
        tokenProvider: () async {
          n++;
          if (fail) throw StateError('offline');
          return CronosToken('t', DateTime.now().add(const Duration(minutes: 2)));
        },
      );
      session.handle(_msg({'type': 'ready'}));
      time.flushMicrotasks();
      fail = true;
      time.elapse(const Duration(minutes: 1, seconds: 1));
      expect(errors.single.fromServer, isFalse);
      time.elapse(const Duration(seconds: 31));
      expect(n, 3);
      session.dispose();
    });
  });

  test('relays what the page says', () async {
    var loads = 0;
    final errors = <CronosError>[];
    final filters = <CronosFilterEvent>[];
    final heights = <double>[];
    final session = FrameSession(
      host: _Page(),
      report: 'r',
      tokenProvider: () async => CronosToken('t', DateTime.now().add(const Duration(hours: 1))),
      onLoad: () => loads++,
      onError: errors.add,
      onFilter: filters.add,
      onHeight: heights.add,
    );
    await session.handle(_msg({'type': 'load', 'report': 'r'}));
    await session.handle(_msg({'type': 'error', 'message': 'This link is no longer valid.'}));
    await session.handle(_msg({
      'type': 'filter', 'name': 'month',
      'value': {'op': 'eq', 'values': ['2026-03']},
      'filters': {'month': {'op': 'eq', 'values': ['2026-03']}},
    }));
    await session.handle(_msg({'type': 'height', 'height': 812.5}));
    await session.handle('not json');
    await session.handle(_msg({'type': 'something new'}));

    expect(loads, 1);
    expect(errors.single.message, 'This link is no longer valid.');
    expect(errors.single.fromServer, isTrue);
    expect(filters.single.name, 'month');
    expect(filters.single.value, const CronosFilter('eq', ['2026-03']));
    expect(session.filters['month'], const CronosFilter('eq', ['2026-03']));
    expect(heights, [812.5]);
    session.dispose();
  });

  test('a cleared filter arrives as null', () async {
    final events = <CronosFilterEvent>[];
    final session = FrameSession(
      host: _Page(), report: 'r', onFilter: events.add,
      tokenProvider: () async => CronosToken('t', DateTime.now()),
    );
    await session.handle(_msg({'type': 'filter', 'name': 'month', 'value': null, 'filters': {}}));
    expect(events.single.value, isNull);
    expect(session.filters, isEmpty);
    session.dispose();
  });

  test('reads expiresAt as integrations/server.ts sends it', () {
    final at = DateTime.utc(2026, 12, 6, 8);
    final s = at.millisecondsSinceEpoch ~/ 1000;
    expect(CronosToken.fromJson({'token': 't', 'expiresAt': s}).expiresAt, at);
    expect(CronosToken.fromJson({'token': 't', 'expiresAt': s * 1000}).expiresAt, at);
    expect(CronosToken.fromJson({'token': 't', 'expiresAt': at.toIso8601String()}).expiresAt, at);
    expect(() => CronosToken.fromJson({'token': 't'}), throwsFormatException);
  });
}
