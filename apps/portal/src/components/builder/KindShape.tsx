import type { TileKind } from '../../lib/types'

/*
 * A drawing per block kind, in a 120×70 box.
 *
 * One set, read in two places: the canvas draws a kind it has no component
 * for with it (BlockSketch), and the palette draws every kind with it, small,
 * so an author picks a chart by what it looks like rather than by a glyph.
 * The palette used to show `◍` and `⫘`, which named a bubble chart and a
 * sankey only to whoever already knew them.
 */
const s = (n: number) => `var(--color-series-${n})`
const step = (n: number) => `var(--color-step-${n}, var(--color-series-1))`

/** Points around a middle, one per spoke from twelve o'clock: a radar's web. */
function spokes(reach: number[], r: number, cx = 60, cy = 36): string {
  return reach.map((k, i) => {
    const a = -Math.PI / 2 + (i * 2 * Math.PI) / reach.length
    return `${(cx + Math.cos(a) * r * k).toFixed(1)},${(cy + Math.sin(a) * r * k).toFixed(1)}`
  }).join(' ')
}

/** A bullet's shades, darkest furthest from its target. */
const shade = (k: number) => `color-mix(in srgb, var(--color-ink-muted) ${[34, 20, 9][k]}%, var(--color-surface))`

export function shape(kind: TileKind) {
  switch (kind) {
    case 'stat':
      // A figure, its change, and the line it came along.
      return (
        <>
          <text x="10" y="38" fontSize="26" fontWeight="700" fill="var(--color-ink)">$6.2M</text>
          <rect x="10" y="47" width="30" height="10" rx="5" fill="color-mix(in srgb, var(--color-good) 18%, var(--color-surface))" />
          <polyline points="56,56 68,50 80,53 92,44 108,46"
            fill="none" stroke={s(1)} strokeWidth="2" strokeLinejoin="round" />
        </>
      )

    case 'text':
      // A heading and the lines of a note under it.
      return (
        <>
          <rect x="10" y="12" width="64" height="9" rx="2" fill="var(--color-ink-muted)" />
          {[30, 40, 50].map((y, i) => (
            <rect key={y} x="10" y={y} width={i === 2 ? 60 : 100} height="5" rx="1" fill="var(--color-grid)" />
          ))}
        </>
      )

    case 'table':
      // A heading rule and rows: the shape of a list, not of a chart.
      return Array.from({ length: 6 }, (_r, i) => (
        <rect key={i} x="8" y={8 + i * 10} width="104" height="5" rx="1"
          fill={i === 0 ? 'var(--color-ink-muted)' : 'var(--color-grid)'} />
      ))

    case 'line':
      return (
        <>
          <polyline points="8,56 28,42 48,48 68,24 88,32 112,12"
            fill="none" stroke={s(1)} strokeWidth="2.5" strokeLinejoin="round" />
          <polyline points="8,62 28,56 48,58 68,46 88,50 112,40"
            fill="none" stroke={s(2)} strokeWidth="2" strokeLinejoin="round" />
        </>
      )

    case 'column':
      return [48, 34, 56, 24, 42].map((h, i) => (
        <rect key={i} x={12 + i * 21} y={64 - h} width="14" height={h} rx="1" fill={s(1)} />
      ))

    case 'bar':
      return [0.9, 0.66, 0.5, 0.3].map((w, i) => (
        <rect key={i} x="8" y={8 + i * 14} width={w * 104} height="10" rx="2" fill={s(1)} />
      ))

    case 'radar':
      return (
        <>
          {[1, 0.66, 0.33].map((k) => (
            <polygon key={k} points={spokes([k, k, k, k, k], 28)} fill="none"
              stroke="var(--color-line)" strokeWidth="1" />
          ))}
          <polygon points={spokes([0.9, 0.6, 0.8, 0.45, 0.7], 28)} fill={s(1)} fillOpacity="0.18"
            stroke={s(1)} strokeWidth="2" strokeLinejoin="round" />
        </>
      )

    case 'histogram':
      // Touching: the bins are one range, not a row of categories.
      return [10, 22, 38, 50, 44, 30, 18, 8].map((h, i) => (
        <rect key={i} x={8 + i * 13} y={62 - h} width="13" height={h} fill={s(1)}
          stroke="var(--color-surface)" strokeWidth="1" />
      ))

    case 'dotplot':
      // Stacks of dots, one a row, tallest in the middle.
      return [1, 2, 4, 5, 4, 3, 2, 1].map((h, i) => Array.from({ length: h }, (_, k) => (
        <circle key={`${i}-${k}`} cx={15 + i * 13} cy={58 - k * 11} r="5" fill={s(1)} />
      )))

    case 'boxplot':
      return [[24, 18, 30, 40, 52, 58], [60, 10, 20, 28, 38, 46], [96, 22, 32, 36, 44, 54]].map(
        ([x = 0, hi = 0, q3 = 0, med = 0, q1 = 0, lo = 0]) => (
          <g key={x}>
            <line x1={x} x2={x} y1={hi} y2={lo} stroke="var(--color-ink-muted)" strokeWidth="1" />
            <rect x={x - 9} y={q3} width="18" height={q1 - q3} rx="2" fill={s(1)} fillOpacity="0.2"
              stroke={s(1)} strokeWidth="1.5" />
            <line x1={x - 9} x2={x + 9} y1={med} y2={med} stroke={s(1)} strokeWidth="2.5" />
          </g>
        ))

    case 'beeswarm':
      // Two swarms, widest where the dots are thickest, a rule at each median.
      return ([[34, [[0, 12], [0, 20], [-6, 26], [6, 26], [0, 32], [-12, 34], [12, 34], [-6, 38], [6, 38], [0, 44], [-6, 50], [6, 50], [0, 58]]], [86, [[0, 16], [-6, 22], [6, 22], [0, 28], [0, 36], [-6, 40], [6, 40], [-12, 44], [12, 44], [0, 46], [-6, 52], [6, 52], [0, 60]]]] as const).map(([x, dots]) => (
        <g key={x}>
          {dots.map(([dx, y], i) => <circle key={i} cx={x + dx} cy={y} r="3" fill={s(1)} />)}
          <line x1={x - 16} x2={x + 16} y1={x === 34 ? 34 : 42} y2={x === 34 ? 34 : 42} stroke="var(--color-ink)" strokeWidth="2" />
        </g>
      ))

    case 'ecdf':
      // Two stepped lines climbing from none to all, the second further right.
      return [[1, 'M14 64H22V58H30V48H38V34H46V22H54V14H66V10H106'], [2, 'M14 64H40V60H52V52H62V40H72V28H82V18H94V10H106']].map(([k, d]) => (
        <path key={k} d={d as string} fill="none" stroke={s(k as number)} strokeWidth="3" strokeLinejoin="round" />
      ))

    case 'ridgeline':
      // Three curves a row each, each rising into the row behind it.
      return [1, 2, 3].map((k) => {
        const base = 18 + k * 14
        return (
          <path key={k} d={`M6 ${base}C30 ${base} ${34 + k * 10} ${base - 22} ${54 + k * 8} ${base - 22}S${84 + k * 4} ${base} 114 ${base}Z`}
            fill={s(k)} fillOpacity="0.55" stroke={s(k)} strokeWidth="1.5" />
        )
      })

    case 'violin':
      // Three mirrored shapes, each with its middle half and median inside.
      return ([[24, 'M24 8C30 24 34 34 30 46S26 60 24 64C22 60 18 54 18 46S18 24 24 8Z'], [60, 'M60 14C62 22 72 28 70 38S62 52 60 62C58 52 50 48 50 38S58 22 60 14Z'], [96, 'M96 20C100 30 106 40 104 48S98 58 96 62C94 58 88 56 88 48S92 30 96 20Z']] as const).map(([x, d]) => (
        <g key={x}>
          <path d={d} fill={s(1)} fillOpacity="0.18" stroke={s(1)} strokeWidth="1.5" />
          <line x1={x} x2={x} y1={x === 60 ? 30 : 34} y2={x === 60 ? 46 : 52} stroke="var(--color-ink-secondary)" strokeWidth="4" strokeLinecap="round" />
        </g>
      ))

    case 'density':
      // Two smooth curves laid over each other, washed beneath.
      return ([['M6 62C26 62 30 14 50 14S74 56 114 62', 1], ['M6 62C40 62 56 34 74 34S96 60 114 62', 2]] as const).map(([d, k]) => (
        <path key={k} d={`${d}Z`} fill={s(k)} fillOpacity="0.16" stroke={s(k)} strokeWidth="2" />
      ))

    case 'sankey':
      return (
        <>
          {[[10, 6, 30], [10, 38, 20]].map(([x = 0, y = 0, h = 0], i) => (
            <rect key={`l${i}`} x={x} y={y} width="5" height={h} fill={s(i + 1)} />
          ))}
          {[[105, 6, 36], [105, 46, 14]].map(([x = 0, y = 0, h = 0], i) => (
            <rect key={`r${i}`} x={x} y={y} width="5" height={h} fill="var(--color-ink-muted)" />
          ))}
          <path d="M15 6 C60 6 60 6 105 6 L105 30 C60 30 60 30 15 30 Z" fill={s(1)} opacity="0.35" />
          <path d="M15 30 C60 30 60 46 105 46 L105 52 C60 52 60 36 15 36 Z" fill={s(1)} opacity="0.35" />
          <path d="M15 38 C60 38 60 30 105 30 L105 42 C60 42 60 58 15 58 Z" fill={s(2)} opacity="0.35" />
        </>
      )

    case 'sunburst':
      return (
        <>
          <circle cx="60" cy="36" r="17" fill="none" stroke={s(1)} strokeWidth="12"
            strokeDasharray={`${2 * Math.PI * 17 * 0.64} 999`} transform="rotate(-90 60 36)" />
          <circle cx="60" cy="36" r="17" fill="none" stroke={s(2)} strokeWidth="12"
            strokeDasharray={`${2 * Math.PI * 17 * 0.36} 999`}
            strokeDashoffset={`${-2 * Math.PI * 17 * 0.64}`} transform="rotate(-90 60 36)" />
          <circle cx="60" cy="36" r="28" fill="none" stroke={s(1)} strokeOpacity="0.55" strokeWidth="9"
            strokeDasharray={`${2 * Math.PI * 28 * 0.44} 3 ${2 * Math.PI * 28 * 0.19} 999`}
            transform="rotate(-90 60 36)" />
          <circle cx="60" cy="36" r="28" fill="none" stroke={s(2)} strokeOpacity="0.55" strokeWidth="9"
            strokeDasharray={`${2 * Math.PI * 28 * 0.36} 999`}
            strokeDashoffset={`${-2 * Math.PI * 28 * 0.64}`} transform="rotate(-90 60 36)" />
        </>
      )

    case 'calendar':
      // A block of weeks, a few of their days shaded: the texture of a year.
      return Array.from({ length: 7 }, (_row, r) =>
        Array.from({ length: 16 }, (_col, c) => {
          const level = ((r * 16 + c) * 37) % 11
          return (
            <rect key={`${r}-${c}`} x={8 + c * 6.6} y={10 + r * 7} width="5.4" height="5.8" rx="1"
              fill={level > 6 ? s(1) : 'none'} fillOpacity={level > 6 ? 0.25 + (level - 7) * 0.2 : 0}
              stroke={level > 6 ? 'none' : 'var(--color-line)'} strokeWidth="0.6" />
          )
        }))

    case 'bullet':
      return [0.86, 0.52, 0.7].map((v, i) => (
        <g key={i}>
          {[[8, 58], [66, 30], [96, 16]].map(([x, w], k) => (
            <rect key={k} x={x} y={8 + i * 19} width={w} height="13" fill={shade(k)} />
          ))}
          <rect x="8" y={12.5 + i * 19} width={v * 104} height="4" rx="1" fill={s(1)} />
          <rect x="84" y={9 + i * 19} width="2" height="11" fill="var(--color-ink)" />
        </g>
      ))

    case 'pie':
    case 'donut':
      return (
        <>
          {/* Two arcs as stroked circles, the trick the viewer uses: a slice is
              a length of stroke-dasharray, so a pie and a donut differ only in
              how wide the stroke is. */}
          <circle cx="60" cy="35" r={kind === 'donut' ? 22 : 16}
            fill="none" stroke={s(1)} strokeWidth={kind === 'donut' ? 14 : 32}
            strokeDasharray={`${2 * Math.PI * (kind === 'donut' ? 22 : 16) * 0.62} 999`}
            transform="rotate(-90 60 35)" />
          <circle cx="60" cy="35" r={kind === 'donut' ? 22 : 16}
            fill="none" stroke={s(2)} strokeWidth={kind === 'donut' ? 14 : 32}
            strokeDasharray={`${2 * Math.PI * (kind === 'donut' ? 22 : 16) * 0.38} 999`}
            strokeDashoffset={`${-2 * Math.PI * (kind === 'donut' ? 22 : 16) * 0.62}`}
            transform="rotate(-90 60 35)" />
        </>
      )

    case 'scatter':
    case 'bubble':
      return [
        [24, 48, 4], [44, 30, 7], [62, 40, 5], [80, 18, 9], [96, 34, 4],
      ].map(([cx, cy, r], i) => (
        <circle key={i} cx={cx} cy={cy} r={kind === 'bubble' ? r : 4}
          fill={s((i % 3) + 1)} stroke="var(--color-surface)" strokeWidth="1" />
      ))

    case 'funnel':
      return [1, 0.72, 0.46, 0.26].map((w, i) => (
        <rect key={i} x={60 - (w * 100) / 2} y={6 + i * 16} width={w * 100} height="11"
          rx="2" fill={step(i + 1)} />
      ))

    case 'area':
      return (
        <>
          {/* Filled, which is the whole difference from a line — drawn as one
              it was a line chart with a different name on it. */}
          <polygon points="8,56 30,38 52,44 74,22 96,30 112,18 112,64 8,64"
            fill={s(1)} opacity="0.22" />
          <polyline points="8,56 30,38 52,44 74,22 96,30 112,18"
            fill="none" stroke={s(1)} strokeWidth="2" strokeLinejoin="round" />
        </>
      )

    case 'combo':
      return (
        <>
          {/* Bars *and* a line. Drawn with the bar component alone it was
              indistinguishable from a bar chart, which is the one thing a
              combo is not. */}
          {([[10, 34], [32, 24], [54, 40], [76, 18], [98, 28]] as const).map(([x, h], i) => (
            <rect key={i} x={x} y={64 - h} width="14" height={h} rx="1" fill={s(1)} />
          ))}
          <polyline points="17,26 39,34 61,16 83,30 105,12"
            fill="none" stroke={s(2)} strokeWidth="2" strokeLinejoin="round" />
        </>
      )

    case 'timeline':
      // Bars staggered along a calendar, overlapping: what runs when.
      return ([[8, 40], [30, 46], [22, 30], [58, 38], [74, 36]] as const).map(([x, w], i) => (
        <rect key={i} x={x} y={8 + i * 11} width={w} height="7" rx="2" fill={s(i % 3 === 1 ? 2 : 1)} />
      ))

    case 'radial':
      // Three rings swept from twelve o'clock, the outermost furthest.
      return ([[28, 1, 0.75], [20, 2, 0.55], [12, 3, 0.38]] as const).map(([r, k, f]) => {
        const a = f * 2 * Math.PI
        return (
          <g key={k} fill="none" strokeWidth="5" strokeLinecap="round">
            <circle cx="60" cy="35" r={r} stroke="var(--color-line)" opacity="0.5" />
            <path d={`M60 ${35 - r}A${r} ${r} 0 ${f > 0.5 ? 1 : 0} 1 ${60 + r * Math.sin(a)} ${35 - r * Math.cos(a)}`} stroke={s(k)} />
          </g>
        )
      })

    case 'butterfly':
      // A column of names down the middle, a bar either side of it a row.
      return ([[30, 22], [42, 36], [26, 44], [14, 30]] as const).map(([l, r], i) => (
        <g key={i}>
          <rect x={52 - l} y={8 + i * 14} width={l} height="10" rx="2" fill={s(1)} />
          <rect x="68" y={8 + i * 14} width={r} height="10" rx="2" fill={s(2)} />
        </g>
      ))

    case 'slope':
      // Two rules, and a line a row between them: two rising, one falling.
      return (
        <>
          <line x1="22" x2="22" y1="6" y2="64" stroke="var(--color-line)" strokeWidth="1.5" />
          <line x1="98" x2="98" y1="6" y2="64" stroke="var(--color-line)" strokeWidth="1.5" />
          {([[46, 14, 1], [34, 40, 0], [56, 30, 1]] as const).map(([a, b, up], i) => (
            <g key={i} stroke={up ? 'var(--cr-up, #2a78d6)' : 'var(--cr-down, #e34948)'} fill={up ? 'var(--cr-up, #2a78d6)' : 'var(--cr-down, #e34948)'}>
              <line x1="22" x2="98" y1={a} y2={b} strokeWidth="2.5" strokeLinecap="round" />
              <circle cx="22" cy={a} r="4" stroke="none" />
              <circle cx="98" cy={b} r="4" stroke="none" />
            </g>
          ))}
        </>
      )

    case 'lollipop':
      // A stem a row from the left, each ending in a dot.
      return [96, 74, 54, 34].map((w, i) => (
        <g key={i}>
          <rect x="8" y={13 + i * 14} width={w - 8} height="2" rx="1" fill={s(1)} />
          <circle cx={w} cy={14 + i * 14} r="5" fill={s(1)} />
        </g>
      ))

    case 'dumbbell':
      // An open dot and a filled one a row, joined: where each ran from and to.
      return ([[14, 70], [30, 96], [52, 40], [20, 58]] as const).map(([a, b], i) => (
        <g key={i}>
          <line x1={a} x2={b} y1={14 + i * 14} y2={14 + i * 14} stroke="var(--color-line)" strokeWidth="3" strokeLinecap="round" />
          <circle cx={a} cy={14 + i * 14} r="4" fill="var(--color-surface)" stroke="var(--color-ink-muted)" strokeWidth="2" />
          <circle cx={b} cy={14 + i * 14} r="5" fill={s(1)} />
        </g>
      ))

    case 'variance':
      // A line at nothing, and each row's gap off it: right over plan, left
      // under, in the colour that says whether that is good.
      return (
        <>
          <line x1="60" x2="60" y1="6" y2="64" stroke="var(--color-ink-muted)" strokeWidth="1.5" />
          {([[60, 30], [44, 16], [60, 42], [22, 38]] as const).map(([x, w], i) => (
            <rect key={i} x={x} y={10 + i * 14} width={w} height="9" rx="2"
              fill={x < 60 ? 'var(--cr-down, #e34948)' : 'var(--cr-up, #2a78d6)'} />
          ))}
        </>
      )

    case 'candlestick':
      // Wicks and bodies, rising in one tone and falling in the other.
      return ([[16, 14, 52, 22, 40, 1], [38, 10, 44, 18, 34, 1], [60, 6, 40, 12, 26, 0], [82, 16, 54, 24, 42, 0], [104, 8, 46, 14, 30, 1]] as const).map(([x, hi, lo, top, bottom, up], i) => (
        <g key={i} stroke={up ? 'var(--cr-up, #2a78d6)' : 'var(--cr-down, #e34948)'} fill={up ? 'var(--cr-up, #2a78d6)' : 'var(--cr-down, #e34948)'}>
          <line x1={x} x2={x} y1={hi} y2={lo} strokeWidth="1.5" />
          <rect x={x - 5} y={top} width="10" height={bottom - top} rx="1" />
        </g>
      ))

    case 'control':
      // A band behind a line, its average dashed through it, and one point
      // above the band in red.
      return (
        <>
          <rect x="6" y="18" width="108" height="30" fill={s(1)} opacity="0.12" />
          <line x1="6" x2="114" y1="33" y2="33" stroke={s(1)} strokeWidth="1.5" strokeDasharray="4 3" />
          <polyline points="12,36 30,30 48,38 66,28 84,34 102,8" fill="none" stroke={s(1)} strokeWidth="3" strokeLinejoin="round" />
          <circle cx="102" cy="8" r="5" fill="var(--cr-serious, #d03b3b)" />
        </>
      )

    case 'tree':
      // A root on the left, two boxes off it, and two more off the first.
      return (
        <>
          <path d="M34 35H42V18H50M34 35H42V52H50M84 18H90V10H96M84 18H90V26H96" fill="none"
            stroke="var(--color-ink-muted)" strokeWidth="1.5" strokeOpacity="0.6" />
          <rect x="6" y="28" width="28" height="14" rx="3" fill={s(1)} />
          {([[50, 11], [50, 45], [96, 3], [96, 19]] as const).map(([x, y], i) => (
            <rect key={i} x={x} y={y} width={x > 90 ? 20 : 34} height="14" rx="3" fill={s(1)} opacity="0.35" />
          ))}
        </>
      )

    case 'waffle':
      // Ten by five squares, filled in order by three parts and the rest empty.
      return Array.from({ length: 40 }, (_, k) => (
        <rect key={k} x={10 + (k % 10) * 10.4} y={10 + Math.floor(k / 10) * 13} width="8.4" height="11" rx="1.5"
          fill={k < 18 ? s(1) : k < 29 ? s(2) : k < 35 ? s(3) : 'var(--color-surface)'}
          stroke={k < 35 ? 'none' : 'var(--color-ink-muted)'} strokeOpacity="0.4" />
      ))

    case 'marimekko':
      // Columns of different widths, each split into shares top to bottom.
      return ([[6, 46, [24, 20]], [54, 34, [12, 32]], [90, 24, [30, 14]]] as const).map(([x, w, [a, b]], i) => (
        <g key={i}>
          <rect x={x} y="6" width={w} height={a} rx="2" fill={s(1)} />
          <rect x={x} y={8 + a} width={w} height={b} rx="2" fill={s(2)} />
          <rect x={x} y={10 + a + b} width={w} height={54 - a - b} rx="2" fill={s(3)} />
        </g>
      ))

    case 'cohort':
      // A triangle of cells, each row one shorter than the one above and
      // fading left to right, as an intake thins out.
      return [4, 3, 2, 1].map((len, i) => Array.from({ length: len }, (_, j) => (
        <rect key={`${i}-${j}`} x={10 + j * 26} y={6 + i * 15} width="24" height="13" rx="2"
          fill={s(1)} opacity={1 - j * 0.22} />
      )))

    case 'bump':
      // Three lines changing places from column to column, a dot at each.
      return ([[1, 2, 3, 1], [2, 1, 1, 3], [3, 3, 2, 2]] as const).map((ranks, i) => (
        <g key={i}>
          <polyline points={ranks.map((r, j) => `${18 + j * 28},${r * 18 - 2}`).join(' ')}
            fill="none" stroke={s(i + 1)} strokeWidth="3" strokeLinejoin="round" />
          {ranks.map((r, j) => <circle key={j} cx={18 + j * 28} cy={r * 18 - 2} r="4.5" fill={s(i + 1)} />)}
        </g>
      ))

    case 'diverging':
      // Each row's parts either side of a middle line: orange to the left,
      // blue to the right.
      return (
        <>
          {([[34, 14, 10, 30], [20, 22, 12, 40], [44, 8, 6, 22], [28, 16, 14, 34]] as const).map(([a, b, c, d], i) => (
            <g key={i}>
              <rect x={60 - c / 2 - b - a} y={10 + i * 14} width={a} height="9" fill="var(--cr-div-6, #a33f12)" />
              <rect x={60 - c / 2 - b} y={10 + i * 14} width={b} height="9" fill="var(--cr-div-4, #f7c6ab)" />
              <rect x={60 - c / 2} y={10 + i * 14} width={c} height="9" fill="var(--color-line)" />
              <rect x={60 + c / 2} y={10 + i * 14} width={d} height="9" fill="var(--cr-div-2, #3987e5)" />
            </g>
          ))}
          <line x1="60" x2="60" y1="6" y2="64" stroke="var(--color-ink)" strokeWidth="1.5" />
        </>
      )

    case 'pareto':
      // Columns falling away, and the running share rising over them to the
      // top: the few that make most of it.
      return (
        <>
          {([[10, 44], [32, 28], [54, 16], [76, 10], [98, 6]] as const).map(([x, h], i) => (
            <rect key={i} x={x} y={64 - h} width="14" height={h} rx="1" fill={s(1)} />
          ))}
          <polyline points="17,34 39,22 61,15 83,11 105,8"
            fill="none" stroke={s(2)} strokeWidth="2" strokeLinejoin="round" />
        </>
      )

    case 'waterfall':
      return [
        [8, 40, 22], [28, 26, 14], [48, 20, 6], [68, 26, 18], [88, 10, 44],
      ].map(([x, y, h], i) => (
        <rect key={i} x={x} y={y} width="16" height={h} rx="1"
          fill={i === 4 ? 'var(--color-ink-muted)' : i === 3 ? s(8) : s(1)} />
      ))

    case 'heatmap':
      return Array.from({ length: 4 }, (_row, r) =>
        Array.from({ length: 6 }, (_col, c) => (
          <rect key={`${r}-${c}`} x={6 + c * 19} y={6 + r * 15} width="17" height="13" rx="1"
            fill={s(1)} opacity={0.15 + ((r * 6 + c) % 6) * 0.17} />
        )))

    case 'pivot':
      // A grid of figures: a heading row, a label down the left, and the
      // totals along the bottom and the right in the darker ink.
      return Array.from({ length: 5 }, (_row, r) =>
        Array.from({ length: 5 }, (_col, c) => (
          <rect key={`${r}-${c}`} x={6 + c * 22} y={6 + r * 12} rx="1"
            width={c === 0 ? 18 : 14} height="4"
            fill={r === 0 || c === 0 ? 'var(--color-ink-muted)' : r === 4 || c === 4 ? 'var(--color-ink)' : s(1)}
            opacity={r === 0 || c === 0 ? 0.5 : 0.8} />
        )))

    case 'treemap':
      return [
        [4, 4, 62, 40], [4, 46, 62, 20], [68, 4, 48, 24], [68, 30, 48, 36],
      ].map(([x, y, w, h], i) => (
        <rect key={i} x={x} y={y} width={w} height={h} rx="1"
          fill={s(i + 1)} stroke="var(--color-surface)" strokeWidth="2" />
      ))

    case 'map':
      return (
        <>
          {/* A shape that reads as land without claiming to be anywhere. */}
          <path d="M14 46 L26 18 L48 12 L70 22 L92 14 L106 34 L96 58 L62 62 L34 56 Z"
            fill={s(1)} opacity="0.35" stroke={s(1)} strokeWidth="1" />
          <circle cx="46" cy="34" r="4" fill={s(2)} stroke="var(--color-surface)" strokeWidth="1" />
          <circle cx="82" cy="40" r="6" fill={s(2)} stroke="var(--color-surface)" strokeWidth="1" />
        </>
      )

    case 'gauge':
      return (
        <>
          {/* The figure belongs inside the dial. As a stat tile this was a
              number adrift in a card three times its height. */}
          <text x="60" y="47" textAnchor="middle" fontSize="15" fontWeight="650"
            fill="var(--color-ink)">68%</text>
          <circle cx="60" cy="42" r="26" fill="none" stroke="var(--color-line)" strokeWidth="9"
            strokeLinecap="round" strokeDasharray={`${2 * Math.PI * 26 * (240 / 360)} 999`}
            transform="rotate(150 60 42)" />
          <circle cx="60" cy="42" r="26" fill="none" stroke={s(1)} strokeWidth="9"
            strokeLinecap="round" strokeDasharray={`${2 * Math.PI * 26 * (240 / 360) * 0.68} 999`}
            transform="rotate(150 60 42)" />
        </>
      )

    default:
      // Every kind the canvas draws for real is handled before this file is
      // reached; anything else is a palette entry added without a sketch, and
      // a plain frame says so better than an empty cell.
      return <rect x="6" y="10" width="108" height="50" rx="3" fill="var(--color-grid)" />
  }
}
