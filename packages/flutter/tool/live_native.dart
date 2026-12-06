// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1

/*
The native renderer's data path against a real cronosd, run by
scripts/live-flutter.sh: the client the widget uses, the decision auto mode
makes, a tap's filter and a mark's rows — with the server's real payloads,
which is the seam a field name or a JSON shape breaks at.
*/

import 'dart:io';

import 'package:cronos_flutter/src/events.dart';
import 'package:cronos_flutter/src/native/client.dart';
import 'package:cronos_flutter/src/native/model.dart';
import 'package:cronos_flutter/src/native/picks.dart';
import 'package:cronos_flutter/src/native/support.dart';
import 'package:cronos_flutter/src/token.dart';

Future<void> main() async {
  final api = Uri.parse(Platform.environment['CRONOS_BASE']!);
  final billing = Platform.environment['CRONOS_TOKEN']!;
  final pnl = Platform.environment['CRONOS_TOKEN_PNL']!;
  var fails = 0;
  void ok(String name, bool cond) {
    stdout.writeln('  ${cond ? 'ok  ' : 'FAIL'} $name');
    if (!cond) fails++;
  }

  String stat(Report r) => r.blocks.whereType<StatBlock>().first.value;

  var asked = 0;
  final client = ReportClient(api, () async {
    asked++;
    return CronosToken(billing, DateTime.now().add(const Duration(minutes: 10)));
  });
  final report = await client.report('billing-summary', {});
  ok('the report arrives and parses (${report.blocks.length} blocks)', report.blocks.length == 5);
  ok('auto draws it natively: every block is one Flutter draws in full', drawsReportNatively(report));
  ok('the stat is the server\'s total (60,171.25)', stat(report) == '60,171.25');

  final bar = report.blocks.whereType<ChartBlock>().first;
  final actions = actionsFor(bar, x: 'Jul 2026');
  final filter = actions.firstWhere((a) => a.filter != null);
  final narrowed = await client.report('billing-summary', {filter.filter!: filter.value!});
  ok('a tapped month filters the report as the web does (23,920.75)', stat(narrowed) == '23,920.75');

  final rows = await client.rows('billing-summary', bar.drill!, x: 'Jul 2026', filters: {});
  ok('the rows behind a bar come back (${rows.table.rows.length} rows)', rows.table.rows.isNotEmpty);
  ok('and they are July\'s', rows.table.rows.every((r) => r.any((c) => c.startsWith('2026-07'))));
  ok('one token served every request', asked == 1);

  final pnlClient = ReportClient(api, () async => CronosToken(pnl, DateTime.now().add(const Duration(minutes: 10))));
  final mixed = await pnlClient.report('management-pnl', {});
  ok('auto sends a report with a waterfall and a timeline to the web', !drawsReportNatively(mixed));

  final refused = ReportClient(api, () async => CronosToken('v1.bm9wZQ.bm9wZQ', DateTime.now().add(const Duration(hours: 1))));
  try {
    await refused.report('billing-summary', {});
    ok('a refused token is an error', false);
  } on CronosError catch (e) {
    ok('a refused token is shown in the server\'s words', e.message.contains('no longer valid'));
  }

  final dumps = Platform.environment['LIVE_FIXTURES'];
  if (dumps != null) {
    // Fresh payloads for the screenshot test, from this server.
    for (final (name, tok) in [('billing-summary', billing), ('management-pnl', pnl)]) {
      final res = await HttpClient().postUrl(api.resolve('/v1/embed/reports/$name')).then((r) {
        r.headers.set('authorization', 'Bearer $tok');
        r.write('{"filters":{}}');
        return r.close();
      });
      await res.pipe(File('$dumps/$name.json').openWrite());
    }
  }
  for (final c in [client, pnlClient, refused]) {
    c.close();
  }
  stdout.writeln(fails > 0 ? '\n$fails failed' : '\nall passed');
  exit(fails > 0 ? 1 : 0);
}
