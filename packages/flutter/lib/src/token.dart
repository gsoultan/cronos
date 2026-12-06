// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1

/// An embed token, as the app's own backend signed it, and when it stops
/// working.
///
/// The app never signs one itself: the key that does lives on its server, the
/// same as for a web page. See integrations/token.ts in the cronos repository
/// for the thirty lines a backend needs.
class CronosToken {
  const CronosToken(this.value, this.expiresAt);

  /// `v1.<payload>.<mac>`.
  final String value;
  final DateTime expiresAt;

  /// `{token, expiresAt}` as integrations/server.ts answers it, `expiresAt` in
  /// seconds or milliseconds since 1970 or as an ISO 8601 string.
  factory CronosToken.fromJson(Map<String, Object?> json) {
    final at = json['expiresAt'];
    final DateTime expires = switch (at) {
      int s when s < 100000000000 => DateTime.fromMillisecondsSinceEpoch(s * 1000, isUtc: true),
      int ms => DateTime.fromMillisecondsSinceEpoch(ms, isUtc: true),
      String iso => DateTime.parse(iso),
      _ => throw FormatException('expiresAt is missing or not a time: $at'),
    };
    return CronosToken(json['token'] as String, expires);
  }

  @override
  String toString() => 'CronosToken(expires $expiresAt)';
}

/// Asks the app's backend for a fresh token. Called once to open a report and
/// again before each token runs out.
typedef CronosTokenProvider = Future<CronosToken> Function();
