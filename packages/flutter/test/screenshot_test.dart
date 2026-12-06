// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1

// Pictures of the native renderer, for a person to look at: a phone-sized
// screen per fixture, with real fonts. Skipped unless SHOTS names a folder.
//
//   SHOTS=/tmp/shots flutter test test/screenshot_test.dart

import 'dart:convert';
import 'dart:io';
import 'dart:ui' as ui;

import 'package:cronos_flutter/cronos_flutter.dart';
import 'package:cronos_flutter/src/native/native_report.dart';
// ignore: deprecated_member_use
import 'package:flutter/material.dart';
import 'package:flutter/rendering.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

final _shots = Platform.environment['SHOTS'];

Future<void> _fonts() async {
  final cache = '${Platform.environment['FLUTTER_ROOT'] ?? '/opt/sdk/flutter'}/bin/cache/artifacts/material_fonts';
  final roboto = FontLoader('Roboto');
  for (final w in ['Regular', 'Medium', 'Bold']) {
    roboto.addFont(File('$cache/Roboto-$w.ttf').readAsBytes().then(ByteData.sublistView));
  }
  await roboto.load();
  final icons = FontLoader('MaterialIcons')..addFont(File('$cache/MaterialIcons-Regular.otf').readAsBytes().then(ByteData.sublistView));
  await icons.load();
}

void main() {
  for (final (name, mode) in [('billing-summary', 'native'), ('management-pnl', 'native')]) {
    testWidgets('$name drawn $mode', (tester) async {
      await tester.runAsync(_fonts);
      tester.view.physicalSize = const Size(390 * 2, 1600 * 2);
      tester.view.devicePixelRatio = 2;
      addTearDown(tester.view.reset);
      final body = File('test/fixtures/$name.json').readAsBytesSync();
      final client = MockClient((_) async => http.Response.bytes(body, 200));
      final key = GlobalKey();
      await tester.pumpWidget(RepaintBoundary(
        key: key,
        child: MaterialApp(
          debugShowCheckedModeBanner: false,
          theme: ThemeData(colorSchemeSeed: const Color(0xFF2A78D6), fontFamily: 'Roboto'),
          home: Scaffold(
            appBar: AppBar(title: Text(jsonDecode(utf8.decode(body))['title'] as String)),
            body: NativeReport(
              endpoint: Uri.parse('https://reports.example'),
              report: name,
              tokenProvider: () async => CronosToken('t', DateTime.now().add(const Duration(hours: 1))),
              httpClient: client,
            ),
          ),
        ),
      ));
      await tester.pumpAndSettle();
      await tester.runAsync(() async {
        final boundary = key.currentContext!.findRenderObject()! as RenderRepaintBoundary;
        final image = await boundary.toImage(pixelRatio: 2);
        final png = await image.toByteData(format: ui.ImageByteFormat.png);
        await File('$_shots/native-$name.png').writeAsBytes(png!.buffer.asUint8List());
      });
    }, skip: _shots == null);
  }
}
