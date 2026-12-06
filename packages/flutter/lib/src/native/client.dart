// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1

import 'dart:convert';

import 'package:http/http.dart' as http;

import '../events.dart';
import '../filter.dart';
import '../token.dart';
import 'model.dart';

/// The embed API, as the web element calls it, from Dart.
///
/// The same routes and the same token: `POST /v1/embed/reports/{name}` and
/// `/rows`, `Authorization: Bearer`. A native app sends no Origin, so no CORS
/// entry is involved.
class ReportClient {
  ReportClient(this.endpoint, this.tokenProvider, {http.Client? client, this.renewBefore = const Duration(seconds: 30)})
      : _http = client ?? http.Client();

  final Uri endpoint;
  final CronosTokenProvider tokenProvider;
  final Duration renewBefore;
  final http.Client _http;
  CronosToken? _token;

  /// The report under these filters.
  Future<Report> report(String name, CronosFilters filters) async =>
      Report.fromJson(await _post('/v1/embed/reports/${Uri.encodeComponent(name)}', {'filters': filtersToJson(filters)}));

  /// The rows behind one mark of a chart, under the same filters.
  Future<MarkRows> rows(String name, Drill drill, {String? x, String? series, required CronosFilters filters}) async =>
      MarkRows.fromJson(await _post('/v1/embed/reports/${Uri.encodeComponent(name)}/rows', {
        'output': drill.output,
        'block': drill.block,
        if (x != null) 'x': x,
        if (series != null) 'series': series,
        'filters': filtersToJson(filters),
      }));

  /// Forgets the token, so the next request asks for a fresh one.
  void forgetToken() => _token = null;

  void close() => _http.close();

  /* A token is reused until it is close to its end, then replaced before the
     request rather than after a refusal: a refusal is a reader looking at an
     error. */
  Future<String> _bearer() async {
    final held = _token;
    if (held != null && held.expiresAt.difference(DateTime.now()) > renewBefore) return held.value;
    try {
      final fresh = await tokenProvider();
      _token = fresh;
      return fresh.value;
    } on Object catch (e) {
      throw CronosError('Could not get a token to open the report: $e', fromServer: false);
    }
  }

  Future<Json> _post(String path, Json body) async {
    final token = await _bearer();
    final http.Response res;
    try {
      res = await _http.post(endpoint.resolve(path),
          headers: {'authorization': 'Bearer $token', 'content-type': 'application/json'}, body: jsonEncode(body));
    } on Object {
      throw const CronosError('Could not reach the report server. Check your connection and try again.');
    }
    if (res.statusCode != 200) throw CronosError(_message(res));
    final decoded = jsonDecode(utf8.decode(res.bodyBytes));
    return decoded is Map ? Map<String, Object?>.from(decoded) : const {};
  }
}

/// The server's own words, as the web element shows them.
String _message(http.Response res) {
  try {
    final body = jsonDecode(res.body);
    if (body is Map) {
      final said = body['error'] ?? body['message'];
      if (said is String && said.isNotEmpty) return said;
    }
  } on FormatException {
    // A proxy or a gateway, not the API.
  }
  return res.statusCode == 401 || res.statusCode == 403
      ? 'This report link is no longer valid.'
      : 'The report could not be loaded (${res.statusCode}).';
}
