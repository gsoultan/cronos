// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1

import 'package:flutter/widgets.dart';

/// Colours for a native report. The defaults are the web element's, so a
/// report looks the same drawn either way; an app passes its own to match its
/// brand.
@immutable
class CronosPalette {
  const CronosPalette({
    this.series = const [
      Color(0xFF2A78D6), Color(0xFFEB6834), Color(0xFF1BAF7A), Color(0xFFEDA100),
      Color(0xFFE87BA4), Color(0xFF008300), Color(0xFF4A3AA7), Color(0xFFE34948),
    ],
    this.good = const Color(0xFF006300),
    this.bad = const Color(0xFFC1312F),
    this.ramp = const [Color(0xFFCDE2FB), Color(0xFF86B6EF), Color(0xFF3987E5), Color(0xFF1C5CAB), Color(0xFF0D366B)],
  });

  /// One colour per series slot, reused past the end.
  final List<Color> series;
  final Color good;
  final Color bad;

  /// A table's heatmap shades, lightest first.
  final List<Color> ramp;

  Color slot(int i) => series[i % series.length];

  Color shade(int step) => ramp[step.clamp(0, ramp.length - 1)];
}
