// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1

// ignore: deprecated_member_use
import 'package:flutter/material.dart';
import 'package:http/http.dart' as http;

import '../controller.dart';
import '../events.dart';
import '../filter.dart';
import '../states.dart';
import '../token.dart';
import 'blocks.dart';
import 'charts.dart';
import 'client.dart';
import 'filter_sheet.dart';
import 'model.dart';
import 'palette.dart';
import 'panel.dart';
import 'picks.dart';
import 'support.dart';

/// The native renderer: the report's JSON, drawn by Flutter.
///
/// With [fallBack] set (auto mode), a report holding any block the native
/// renderer does not draw in full is handed back through it, unshown, so the
/// caller can show it on the web instead. Without it (native mode), such a
/// block shows a notice in its place.
class NativeReport extends StatefulWidget {
  const NativeReport({
    super.key,
    required this.endpoint,
    required this.report,
    required this.tokenProvider,
    this.filters = const {},
    this.showFilterBar = true,
    this.palette = const CronosPalette(),
    this.controller,
    this.fallBack,
    this.onLoad,
    this.onError,
    this.onFilter,
    this.loadingBuilder,
    this.errorBuilder,
    this.httpClient,
  });

  final Uri endpoint;
  final String report;
  final CronosTokenProvider tokenProvider;
  final CronosFilters filters;
  final bool showFilterBar;
  final CronosPalette palette;
  final CronosController? controller;
  final VoidCallback? fallBack;
  final VoidCallback? onLoad;
  final ValueChanged<CronosError>? onError;
  final ValueChanged<CronosFilterEvent>? onFilter;
  final WidgetBuilder? loadingBuilder;
  final Widget Function(BuildContext context, CronosError error, VoidCallback retry)? errorBuilder;

  /// For tests.
  final http.Client? httpClient;

  @override
  State<NativeReport> createState() => _NativeReportState();
}

class _NativeReportState extends State<NativeReport> implements ReportDriver {
  late ReportClient _client = _newClient();
  late CronosFilters _filters = Map.of(widget.filters);
  Report? _report;
  CronosError? _error;
  bool _loading = true;
  int _asked = 0;

  ReportClient _newClient() => ReportClient(widget.endpoint, widget.tokenProvider, client: widget.httpClient);

  @override
  void initState() {
    super.initState();
    widget.controller?.attach(this);
    _load();
  }

  @override
  void didUpdateWidget(NativeReport old) {
    super.didUpdateWidget(old);
    if (old.endpoint != widget.endpoint) {
      _client.close();
      _client = _newClient();
    }
    if (old.controller != widget.controller) {
      old.controller?.attach(null);
      widget.controller?.attach(this);
    }
    final filtersChanged = !_same(old.filters, widget.filters);
    if (filtersChanged) _filters = Map.of(widget.filters);
    if (old.endpoint != widget.endpoint || old.report != widget.report || filtersChanged) _load();
  }

  @override
  void dispose() {
    widget.controller?.attach(null);
    _client.close();
    super.dispose();
  }

  @override
  CronosFilters get filters => Map.unmodifiable(_filters);

  @override
  Future<void> setFilters(CronosFilters filters) {
    _filters = Map.of(filters);
    return _load();
  }

  @override
  Future<void> reload() {
    _client.forgetToken();
    return _load();
  }

  /* One answer at a time: filters change faster than a report loads, and a
     slow earlier answer landing after a later one would show the wrong
     numbers with nothing saying so. */
  Future<void> _load() async {
    final ask = ++_asked;
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final report = await _client.report(widget.report, _filters);
      if (!mounted || ask != _asked) return;
      if (widget.fallBack != null && !drawsReportNatively(report)) return widget.fallBack!();
      setState(() {
        _report = report;
        _loading = false;
      });
      widget.onLoad?.call();
    } on CronosError catch (e) {
      if (!mounted || ask != _asked) return;
      setState(() {
        _error = e;
        _loading = false;
      });
      widget.onError?.call(e);
    }
  }

  void _setFilter(String name, CronosFilter? value) {
    final next = Map.of(_filters);
    value == null ? next.remove(name) : next[name] = value;
    _filters = next;
    widget.onFilter?.call(CronosFilterEvent(name, value, filters));
    _load();
  }

  @override
  Widget build(BuildContext context) {
    final report = _report;
    final error = _error;
    if (error != null && report == null) return (widget.errorBuilder ?? defaultError)(context, error, reload);
    if (report == null) return (widget.loadingBuilder ?? defaultLoading)(context);
    final children = [
      if (widget.showFilterBar) _filterBar(context, report),
      if (error != null) _banner(context, error),
      for (var i = 0; i < report.blocks.length; i++) _block(context, report, report.blocks[i]),
    ];
    return LayoutBuilder(builder: (context, box) {
      final list = AnimatedOpacity(
        opacity: _loading ? 0.55 : 1,
        duration: const Duration(milliseconds: 150),
        child: box.hasBoundedHeight
            ? RefreshIndicator(
                onRefresh: reload,
                child: ListView.separated(
                  padding: const EdgeInsets.all(12),
                  itemCount: children.length,
                  separatorBuilder: (_, _) => const SizedBox(height: 12),
                  itemBuilder: (_, i) => children[i],
                ),
              )
            : Padding(
                padding: const EdgeInsets.all(12),
                child: Column(children: [
                  for (final c in children) Padding(padding: const EdgeInsets.only(bottom: 12), child: c),
                ]),
              ),
      );
      // Chips, banners and ink need a Material above them; an app may not
      // have put one there.
      return Material(type: MaterialType.transparency, child: list);
    });
  }

  Widget _banner(BuildContext context, CronosError e) => MaterialBanner(
        content: Text(e.message),
        actions: [TextButton(onPressed: reload, child: const Text('Try again'))],
      );

  Widget _filterBar(BuildContext context, Report report) {
    if (report.filters.isEmpty) return const SizedBox.shrink();
    final label = {for (final f in report.filters) f.name: f.label};
    return Wrap(spacing: 8, runSpacing: 8, crossAxisAlignment: WrapCrossAlignment.center, children: [
      ActionChip(
        avatar: const Icon(Icons.tune, size: 18),
        label: Text(_filters.isEmpty ? 'Filters' : 'Filters · ${_filters.length}'),
        onPressed: () async {
          final next = await showFilterSheet(context, report.filters, _filters);
          if (next != null && mounted) setFilters(next);
        },
      ),
      for (final e in _filters.entries)
        InputChip(
          label: Text('${label[e.key] ?? e.key}: ${describe(e.value)}'),
          onDeleted: () => _setFilter(e.key, null),
          deleteButtonTooltipMessage: 'Clear ${label[e.key] ?? e.key}',
        ),
    ]);
  }

  Widget _block(BuildContext context, Report report, Block b) {
    final Widget body = !drawsNatively(b)
        ? const _NotHere()
        : switch (b) {
            StatBlock() => StatView(b, palette: widget.palette),
            TextBlock() => TextView(b),
            TableBlock() => TableView(b, palette: widget.palette),
            ChartBlock() => chartView(b, widget.palette, (x, series) => _mark(context, b, x, series)),
            OtherBlock() => const _NotHere(),
          };
    return Panel(title: b.title, ignored: b.ignored, filters: report.filters, child: body);
  }

  Future<void> _mark(BuildContext context, ChartBlock b, String x, String? series) async {
    final actions = actionsFor(b, x: x, series: series);
    if (actions.isEmpty) return;
    final chosen = await showModalBottomSheet<MarkAction>(
      context: context,
      showDragHandle: true,
      builder: (context) => SafeArea(
        child: Column(mainAxisSize: MainAxisSize.min, crossAxisAlignment: CrossAxisAlignment.stretch, children: [
          Padding(
            padding: const EdgeInsets.fromLTRB(20, 0, 20, 8),
            child: Text(series == null ? '${b.title} · $x' : '${b.title} · $x · $series',
                style: Theme.of(context).textTheme.bodySmall),
          ),
          for (final a in actions)
            ListTile(
              leading: Icon(a.rows == null ? Icons.filter_alt_outlined : Icons.table_rows_outlined),
              title: Text(a.text),
              onTap: () => Navigator.pop(context, a),
            ),
          const SizedBox(height: 8),
        ]),
      ),
    );
    if (chosen == null || !mounted) return;
    if (chosen.rows case final r?) return _showRows(b, r.x, r.series);
    _setFilter(chosen.filter!, chosen.value);
  }

  Future<void> _showRows(ChartBlock b, String? x, String? series) async {
    final rows = _client.rows(widget.report, b.drill!, x: x, series: series, filters: _filters);
    await showModalBottomSheet<void>(
      context: context,
      isScrollControlled: true,
      showDragHandle: true,
      builder: (context) => DraggableScrollableSheet(
        expand: false,
        initialChildSize: 0.7,
        builder: (context, scroll) => FutureBuilder<MarkRows>(
          future: rows,
          builder: (context, got) {
            if (got.hasError) {
              final e = got.error;
              return Center(child: Text(e is CronosError ? e.message : 'The rows could not be loaded.'));
            }
            final m = got.data;
            if (m == null) return const Center(child: CircularProgressIndicator());
            return ListView(controller: scroll, padding: const EdgeInsets.fromLTRB(16, 0, 16, 24), children: [
              Text(m.title, style: Theme.of(context).textTheme.titleMedium),
              const SizedBox(height: 8),
              TableView(m.table, palette: widget.palette),
              if (m.more)
                Padding(
                  padding: const EdgeInsets.only(top: 8),
                  child: Text('Showing the first ${m.table.rows.length} rows', style: Theme.of(context).textTheme.bodySmall),
                ),
            ]);
          },
        ),
      ),
    );
  }
}

/// In place of a block the native renderer does not draw.
class _NotHere extends StatelessWidget {
  const _NotHere();

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    return Row(children: [
      Icon(Icons.insert_chart_outlined, color: theme.colorScheme.onSurfaceVariant),
      const SizedBox(width: 10),
      Expanded(
        child: Text('This chart is not drawn in the app yet. Use the web renderer to see it.',
            style: theme.textTheme.bodySmall?.copyWith(color: theme.colorScheme.onSurfaceVariant)),
      ),
    ]);
  }
}

bool _same(CronosFilters a, CronosFilters b) =>
    a.length == b.length && a.entries.every((e) => b[e.key] == e.value);
