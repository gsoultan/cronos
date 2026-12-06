// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1

// A cronos report in a Flutter app, against the example host backend in
// integrations/server.ts. See the package README for the steps.
//
//   flutter run --dart-define=CRONOS_URL=http://10.0.2.2:8787 \
//               --dart-define=BACKEND_URL=http://10.0.2.2:5301

import 'dart:convert';
import 'dart:io';

import 'package:cronos_flutter/cronos_flutter.dart';
// ignore: deprecated_member_use
import 'package:flutter/material.dart';

const cronosUrl = String.fromEnvironment('CRONOS_URL', defaultValue: 'http://10.0.2.2:8787');
const backendUrl = String.fromEnvironment('BACKEND_URL', defaultValue: 'http://10.0.2.2:5301');

void main() => runApp(const MaterialApp(home: ReportScreen()));

/// Your backend signs the token: never this app, which holds no key.
/// integrations/server.ts answers POST /api/report-token with
/// `{token, expiresAt}` for whoever is signed in. Here the example signs in as
/// Alice first; your app sends the session it already has.
Future<CronosToken> fetchToken() async {
  final client = HttpClient();
  try {
    final signIn = await client.postUrl(Uri.parse('$backendUrl/api/sign-in'));
    signIn.headers.contentType = ContentType.json;
    signIn.write(jsonEncode({'user': 'alice'}));
    final session = await signIn.close();
    await session.drain<void>();

    final request = await client.postUrl(Uri.parse('$backendUrl/api/report-token'));
    request.cookies.addAll(session.cookies.where((c) => c.name == 'sid'));
    final response = await request.close();
    final body = await response.transform(utf8.decoder).join();
    if (response.statusCode != 200) throw HttpException('token route answered ${response.statusCode}');
    return CronosToken.fromJson(jsonDecode(body) as Map<String, Object?>);
  } finally {
    client.close();
  }
}

class ReportScreen extends StatefulWidget {
  const ReportScreen({super.key});

  @override
  State<ReportScreen> createState() => _ReportScreenState();
}

class _ReportScreenState extends State<ReportScreen> {
  final controller = CronosController();
  var renderer = CronosRenderer.auto;
  var drawnBy = '';

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: Text('Billing $drawnBy'), actions: [
        PopupMenuButton<CronosRenderer>(
          tooltip: 'Renderer',
          icon: const Icon(Icons.tune),
          initialValue: renderer,
          onSelected: (r) => setState(() => renderer = r),
          itemBuilder: (_) => [
            for (final r in CronosRenderer.values) PopupMenuItem(value: r, child: Text(r.name)),
          ],
        ),
        IconButton(
          tooltip: 'Reload',
          icon: const Icon(Icons.refresh),
          onPressed: controller.reload,
        ),
      ]),
      body: CronosReport(
        endpoint: Uri.parse(cronosUrl),
        report: 'billing-summary',
        tokenProvider: fetchToken,
        controller: controller,
        renderer: renderer,
        onRenderer: (r) => setState(() => drawnBy = '· ${r.name}'),
        onFilter: (e) => ScaffoldMessenger.of(context)
            .showSnackBar(SnackBar(content: Text('Filtered by ${e.name}'))),
      ),
    );
  }
}
