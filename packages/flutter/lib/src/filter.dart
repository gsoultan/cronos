// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1

/// One filter's value, as a report's filter bar sets it:
/// `CronosFilter('between', ['2026-01-01', '2026-12-31'])`,
/// `CronosFilter('in', ['Europe'])`.
///
/// The names are the report's filter names. Which rows a reader may see is
/// decided by the token, never by a filter: a filter only narrows.
class CronosFilter {
  const CronosFilter(this.op, this.values);

  final String op;
  final List<Object?> values;

  Map<String, Object?> toJson() => {'op': op, 'values': values};

  static CronosFilter fromJson(Map<String, Object?> json) => CronosFilter(
        json['op'] as String? ?? '',
        List<Object?>.from(json['values'] as List? ?? const []),
      );

  @override
  bool operator ==(Object other) =>
      other is CronosFilter &&
      other.op == op &&
      other.values.length == values.length &&
      Iterable<int>.generate(values.length).every((i) => other.values[i] == values[i]);

  @override
  int get hashCode => Object.hash(op, Object.hashAll(values));

  @override
  String toString() => 'CronosFilter($op, $values)';
}

/// Every filter a report is under, by name.
typedef CronosFilters = Map<String, CronosFilter>;

Map<String, Object?> filtersToJson(CronosFilters filters) =>
    {for (final e in filters.entries) e.key: e.value.toJson()};

CronosFilters filtersFromJson(Object? json) {
  if (json is! Map) return {};
  return {
    for (final e in json.entries)
      if (e.value is Map) '${e.key}': CronosFilter.fromJson(Map<String, Object?>.from(e.value as Map)),
  };
}
