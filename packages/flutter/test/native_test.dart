// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1

// The fixtures are what a real cronosd answered for two demo reports
// (scripts/live-flutter.sh writes them afresh): the native renderer is held
// to the server's payload, not to one written for it.

import 'dart:convert';
import 'dart:io';

import 'package:cronos_flutter/cronos_flutter.dart';
import 'package:cronos_flutter/src/native/model.dart';
import 'package:cronos_flutter/src/native/native_report.dart';
import 'package:cronos_flutter/src/native/picks.dart';
import 'package:cronos_flutter/src/native/support.dart';
// ignore: deprecated_member_use
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

Map<String, Object?> _fixture(String name) =>
    jsonDecode(File('test/fixtures/$name.json').readAsStringSync()) as Map<String, Object?>;

http.Response _json(Object? body, int status) =>
    http.Response.bytes(utf8.encode(jsonEncode(body)), status, headers: {'content-type': 'application/json'});

Future<CronosToken> _token() async => CronosToken('v1.t.t', DateTime.now().add(const Duration(hours: 1)));

void main() {
  group('which reports draw natively', () {
    test('a report of stats, a bar chart and tables does', () {
      final r = Report.fromJson(_fixture('billing-summary'));
      expect(r.blocks.map(drawsNatively), everyElement(isTrue));
      expect(drawsReportNatively(r), isTrue);
    });

    test('a report with a waterfall, a forecast or a timeline does not', () {
      final r = Report.fromJson(_fixture('management-pnl'));
      expect(drawsReportNatively(r), isFalse);
      final drawn = {for (final b in r.blocks.whereType<ChartBlock>()) b.chart: drawsNatively(b)};
      expect(drawn['waterfall'], isFalse);
      expect(drawn['timeline'], isFalse);
      expect(drawn['donut'], isTrue);
      final forecast = r.blocks.whereType<ChartBlock>().firstWhere((b) => b.fields.contains('forecast'));
      expect(drawsNatively(forecast), isFalse, reason: 'a line it would draw without its forecast');
      expect(r.blocks.whereType<StatBlock>().map(drawsNatively), everyElement(isTrue));
    });

    test('a field the renderer has never heard of sends the block to the web', () {
      final b = Block.fromJson({'kind': 'chart', 'chart': 'column', 'title': 't', 'series': [], 'sparkles': true});
      expect(drawsNatively(b), isFalse);
      expect(drawsNatively(Block.fromJson({'kind': 'gallery', 'title': 't'})), isFalse);
    });

    test('a bar chart below zero is the web\'s', () {
      final b = Block.fromJson({'kind': 'chart', 'chart': 'bar', 'title': 't', 'series': [
        {'label': 'a', 'value': -3, 'formatted': '-3'},
      ]});
      expect(drawsNatively(b), isFalse);
    });
  });

  group('a tap filters as the web element does', () {
    test('months, quarters, years and days become date ranges', () {
      expect(dateSpan('Mar 2026', 'month'), ('2026-03-01', '2026-03-31'));
      expect(dateSpan('Feb 2028', 'month'), ('2028-02-01', '2028-02-29'));
      expect(dateSpan('Q4 2026', 'quarter'), ('2026-10-01', '2026-12-31'));
      expect(dateSpan('2026', 'year'), ('2026-01-01', '2026-12-31'));
      expect(dateSpan('2026-07-02', 'day'), ('2026-07-02', '2026-07-02'));
      expect(dateSpan('March', 'month'), isNull);
    });

    test('a bar offers its filter and its rows', () {
      final bar = Report.fromJson(_fixture('billing-summary')).blocks.whereType<ChartBlock>().first;
      final actions = actionsFor(bar, x: 'Jul 2026');
      expect(actions.map((a) => a.text), ['Filter to Jul 2026', 'Show the rows behind Jul 2026']);
      expect(actions.first.filter, 'period');
      expect(actions.first.value, const CronosFilter('between', ['2026-07-01', '2026-07-31']));
      expect(actions.last.rows, (x: 'Jul 2026', series: null));
    });
  });

  group('NativeReport', () {
    testWidgets('draws the server\'s numbers, and filters when a bar is tapped', (tester) async {
      final asked = <Map<String, Object?>>[];
      final client = MockClient((req) async {
        expect(req.headers['authorization'], 'Bearer v1.t.t');
        asked.add(jsonDecode(req.body) as Map<String, Object?>);
        return _json(_fixture('billing-summary'), 200);
      });
      final filtered = <CronosFilterEvent>[];
      tester.view.physicalSize = const Size(1200, 4000);
      addTearDown(tester.view.reset);
      await tester.pumpWidget(MaterialApp(
        home: Scaffold(
          body: NativeReport(
            endpoint: Uri.parse('https://reports.example'),
            report: 'billing-summary',
            tokenProvider: _token,
            httpClient: client,
            onFilter: filtered.add,
          ),
        ),
      ));
      await tester.pumpAndSettle();
      expect(find.text('60,171.25'), findsWidgets);
      expect(find.text('Billed by month'), findsOneWidget);
      expect(find.textContaining('Not affected by Region'), findsWidgets);

      await tester.tap(find.text('Jul 2026').first);
      await tester.pumpAndSettle();
      await tester.tap(find.text('Filter to Jul 2026'));
      await tester.pumpAndSettle();
      expect(filtered.single.value, const CronosFilter('between', ['2026-07-01', '2026-07-31']));
      expect(asked.last['filters'], {'period': {'op': 'between', 'values': ['2026-07-01', '2026-07-31']}});
      expect(find.textContaining('Period: 2026-07-01 – 2026-07-31'), findsOneWidget);
    });

    testWidgets('in auto mode hands a report it cannot draw in full to the web', (tester) async {
      var fellBack = false;
      final client = MockClient((_) async => _json(_fixture('management-pnl'), 200));
      await tester.pumpWidget(MaterialApp(
        home: NativeReport(
          endpoint: Uri.parse('https://reports.example'),
          report: 'management-pnl',
          tokenProvider: _token,
          httpClient: client,
          fallBack: () => fellBack = true,
        ),
      ));
      await tester.pump(const Duration(milliseconds: 100));
      expect(fellBack, isTrue);
    });

    testWidgets('in native mode shows a notice in place of a chart it does not draw', (tester) async {
      final client = MockClient((_) async => _json(_fixture('management-pnl'), 200));
      await tester.pumpWidget(MaterialApp(
        home: Scaffold(
          body: NativeReport(
            endpoint: Uri.parse('https://reports.example'),
            report: 'management-pnl',
            tokenProvider: _token,
            httpClient: client,
          ),
        ),
      ));
      await tester.pumpAndSettle();
      expect(find.textContaining('not drawn in the app yet'), findsWidgets);
    });

    testWidgets('a refusal is shown in the server\'s words, with a retry', (tester) async {
      var calls = 0;
      final client = MockClient((_) async {
        calls++;
        return _json({'error': 'This link is no longer valid.'}, 401);
      });
      await tester.pumpWidget(MaterialApp(
        home: NativeReport(
          endpoint: Uri.parse('https://reports.example'),
          report: 'r',
          tokenProvider: _token,
          httpClient: client,
        ),
      ));
      await tester.pumpAndSettle();
      expect(find.text('This link is no longer valid.'), findsOneWidget);
      await tester.tap(find.text('Try again'));
      await tester.pumpAndSettle();
      expect(calls, 2);
    });

    testWidgets('the controller drives it', (tester) async {
      final asked = <Object?>[];
      final client = MockClient((req) async {
        asked.add((jsonDecode(req.body) as Map)['filters']);
        return _json(_fixture('billing-summary'), 200);
      });
      final controller = CronosController();
      await tester.pumpWidget(MaterialApp(
        home: NativeReport(
          endpoint: Uri.parse('https://reports.example'),
          report: 'billing-summary',
          tokenProvider: _token,
          httpClient: client,
          controller: controller,
        ),
      ));
      await tester.pumpAndSettle();
      await controller.setFilters({'region': const CronosFilter('contains', ['EU'])});
      await tester.pumpAndSettle();
      expect(asked.last, {'region': {'op': 'contains', 'values': ['EU']}});
      expect(controller.filters.keys, ['region']);
    });
  });
}
