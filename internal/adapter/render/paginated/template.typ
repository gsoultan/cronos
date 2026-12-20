// The one template. Data arrives as JSON; no Typst source is ever generated
// from a report definition — see the package doc for why that is a security
// property and not a style choice.
//
// Nothing here computes. Every number is already a string, formatted by the
// engine that knew the currency and the locale.

#let data = json("data.json")

// No creation date. Typst stamps the time of the compile by default, which
// makes two renders of the same document differ by a second and nothing else,
// and a PDF whose bytes depend on when it was drawn cannot be hashed into the
// run history it is delivered under. When it was delivered is the run's to
// record, not the document's.
#set document(date: none)

// A JSON null arrives as `none`, which has no `.len()` and no `.map()` — so an
// omitted list takes the whole document down rather than drawing nothing. Every
// list this template reads goes through here first, because "a key the payload
// did not carry" is a normal condition between a server and a template that
// ship separately.
#let list-of(v) = if v == none { () } else { v }

#let page-margin = if data.page.marginMm > 0 { data.page.marginMm * 1mm } else { 18mm }

// A group's running header and footer both need to know which group the
// current page belongs to. A page can only answer that by looking backwards at
// the markers laid down in the flow, which is what these queries do.
#let group-at(p) = {
  let starts = query(<stmt-start>).filter(m => m.location().page() <= p)
  if starts.len() == 0 { none } else { starts.last() }
}

// Where page p sits in its recipient's statement: (page, pages), counted from
// the statement's first page, or none on a page that belongs to no statement.
#let stmt-position(p) = {
  let start = group-at(p)
  let ends = query(<stmt-end>).filter(m => m.location().page() >= p)
  if start == none or ends.len() == 0 { return none }
  let s = start.location().page()
  (page: p - s + 1, pages: ends.first().location().page() - s + 1, group: start.value)
}

// What an author's header(ctx) or footer(ctx) is handed. Everything else it
// might want is in data.json, which it may read: it is in the same root, and it
// is this recipient's document and nobody else's.
#let stmt-ctx(pos) = (
  page: pos.page,
  pages: pos.pages,
  group: pos.group,
  title: data.title,
  period: data.period,
  org: data.org,
)

// A report's own line of text: {{page}} and {{pages}} counted within the
// statement. Shown as text, never evaluated, so an author's braces and hashes
// are just characters.
#let furniture-text(t, pos) = {
  set text(size: 8pt, fill: luma(110))
  align(center, t.replace("{{pages}}", str(pos.pages)).replace("{{page}}", str(pos.page)))
}

#let stmt-header = context {
  let pos = stmt-position(here().page())
  if pos == none { return }
  if data.at("headerFile", default: false) {
    import "header.typ": header
    header(stmt-ctx(pos))
  } else if data.at("header", default: none) != none and data.header.at("text", default: "") != "" {
    furniture-text(data.header.text, pos)
  } else {
    set text(size: 8pt, fill: luma(110))
    grid(
      columns: (1fr, auto),
      align(left)[*#data.org.name*],
      align(right)[#pos.group — #data.title],
    )
    v(3pt)
    line(length: 100%, stroke: 0.4pt + luma(200))
  }
}

// Page X of Y, where Y is *this recipient's* statement and not the document's.
// It is the whole point of a burst: everyone receives something that reads as
// though it were produced for them alone.
#let stmt-footer = context {
  let pos = stmt-position(here().page())
  if pos == none { return }
  if data.at("footerFile", default: false) {
    import "footer.typ": footer
    footer(stmt-ctx(pos))
  } else if data.at("footer", default: none) != none and data.footer.at("text", default: "") != "" {
    furniture-text(data.footer.text, pos)
  } else {
    set text(size: 8pt, fill: luma(110))
    grid(
      columns: (1fr, auto, 1fr),
      align(left)[#data.org.name],
      align(center)[Page #pos.page of #pos.pages],
      align(right)[#data.period],
    )
  }
}

#set page(
  paper: if data.page.size != "" { data.page.size } else { "a4" },
  flipped: data.page.orientation == "landscape",
  margin: page-margin,
  header: stmt-header,
  footer: stmt-footer,
)

// One name, and one that ships with the typesetter. System fonts are switched
// off at the command line, so a statement is byte-identical whether it was
// typeset on a laptop that has Helvetica or in a container that has nothing —
// which is what an archived financial document requires. Brand faces arrive
// through TypstCLI.FontDir, never by happening to be installed.
#set text(font: "Libertinus Serif", size: 10pt)
#set table(stroke: none, inset: (x: 4pt, y: 5pt))

#let columns = list-of(data.at("columns", default: ()))
#let col-align = columns.map(c => if c.align == "right" { right } else { left })
// A column of data bars is given a width, so its bars have one to be a share
// of; a column of sparklines is as wide as its line.
#let col-width = columns.map(c => if c.at("bars", default: none) != none { 30mm } else if c.at("spark", default: none) != none { 18mm } else if c.align == "right" { auto } else { 1fr })
// A wide table is set smaller. Its figures take the width they need and its
// names take what is left, so a pivot of twelve months and a total in a
// currency left "Cost of goods" no room at all, and the name was printed
// over the first month's figure.
#let table-size = if columns.len() > 11 { 7.5pt } else if columns.len() > 7 { 9pt } else { 10pt }

#let bill-to(g) = grid(
  columns: (1fr, auto),
  gutter: 12pt,
  [
    #text(size: 8pt, fill: luma(110))[BILL TO]
    #v(3pt)
    #text(weight: "semibold")[#g.label]
    #if "address" in g { for l in g.address [ \ #l ] }
  ],
  align(right)[
    #if "meta" in g {
      for kv in g.meta [
        #text(size: 8pt, fill: luma(110))[#kv.key] #h(6pt) #kv.value \
      ]
    }
  ],
)

// A cell, with what its column draws in it: a data bar behind the figure, as
// long as the server said, or a row's sparkline in place of a figure. Both
// were worked out in Go; nothing here measures a number.
#let cell-of(c, ri, body) = {
  let shades = c.at("shades", default: none)
  if shades != none and ri < shades.len() and shades.at(ri) >= 0 {
    // A shaded pivot's cell: the heatmap's ramp, and paper-white figures on
    // its two darkest steps.
    let s = shades.at(ri)
    let ramp = (rgb("#cde2fb"), rgb("#9ec5f4"), rgb("#6da7ec"), rgb("#3987e5"), rgb("#256abf"), rgb("#104281"))
    return table.cell(fill: ramp.at(calc.min(s, 5)),
      text(fill: if s >= 4 { white } else { luma(35) }, body))
  }
  let bars = c.at("bars", default: none)
  let spark = c.at("spark", default: none)
  if bars != none and ri < bars.len() and bars.at(ri) != 0 {
    let f = bars.at(ri)
    let tone = if f < 0 { rgb("#e34948") } else { rgb("#2a78d6") }
    box(width: 100%, {
      place(left + horizon, rect(width: calc.abs(f) * 100%, height: 1.25em,
        fill: tone.transparentize(80%), stroke: none, radius: 1pt))
      body
    })
  } else if spark != none and ri < spark.len() and spark.at(ri).len() > 1 {
    let pts = spark.at(ri)
    let (w, h) = (16mm, 0.85em)
    let at(i, v) = (i / (pts.len() - 1) * w, (1 - v) * h)
    box(width: w, height: h, {
      place(curve(stroke: (paint: luma(140), thickness: 0.7pt, join: "round"),
        curve.move(at(0, pts.first())),
        ..range(1, pts.len()).map(i => curve.line(at(i, pts.at(i))))))
      let (x, y) = at(pts.len() - 1, pts.last())
      place(dx: x - 1.1pt, dy: y - 1.1pt, circle(radius: 1.1pt, fill: rgb("#2a78d6"), stroke: none))
    })
  } else { body }
}

// The subtotal row. A column carries its total if the subtotal map has its
// field; the first column carries the label instead. The template asks the
// data what a column is rather than being told which index is money.
#let subtotal-row(g) = {
  let sub = if "subtotal" in g { g.subtotal } else { (:) }
  if sub.len() == 0 { return () }
  columns.map(c => if c.field in sub {
    text(weight: "bold")[#sub.at(c.field)]
  } else if c.field == columns.first().field {
    text(weight: "bold")[Total for #g.label]
  } else { [] })
}

// -- Charts ----------------------------------------------------------------
//
// The template draws *marks*, never chart types. Every arrangement decision —
// where a bar sits, how wide a funnel band is, which vertices a pie slice has —
// is made once in Go and arrives here as rectangles, lines, polygons and dots
// in a unit box. See internal/core/document/mark.go for why: a typesetter is
// not a charting library, and a case per chart type here would be fourteen
// drawing routines kept in step with fourteen more in the browser.
//
// Nothing below computes a value. It places what it was given.

// The palette, by the names the marks use. The same hues as the viewer, so a
// PDF and the screen it was read on do not disagree about which series is
// which. Print is a light surface, so these are the light steps.
#let house = (
  "series-1": rgb("#2a78d6"), "series-2": rgb("#eb6834"),
  "series-3": rgb("#1baf7a"), "series-4": rgb("#eda100"),
  "series-5": rgb("#e87ba4"), "series-6": rgb("#008300"),
  "series-7": rgb("#4a3aa7"), "series-8": rgb("#e34948"),
  "step-1": rgb("#86b6ef"), "step-2": rgb("#5598e7"), "step-3": rgb("#2a78d6"),
  "step-4": rgb("#1c5cab"), "step-5": rgb("#104281"),
  "ramp-1": rgb("#cde2fb"), "ramp-2": rgb("#9ec5f4"), "ramp-3": rgb("#6da7ec"),
  "ramp-4": rgb("#3987e5"), "ramp-5": rgb("#256abf"), "ramp-6": rgb("#104281"),
  // A diverging map's two hues, darkest furthest from its midpoint: the ramp's
  // blue below it, the palette's orange above.
  "div-1": rgb("#104281"), "div-2": rgb("#3987e5"), "div-3": rgb("#9ec5f4"),
  "div-4": rgb("#f7c6ab"), "div-5": rgb("#eb7f4c"), "div-6": rgb("#a33f12"),
  "up": rgb("#2a78d6"), "down": rgb("#e34948"), "neutral": rgb("#8c8981"),
  "good": rgb("#15803d"),
  "line": rgb("#e1e0d9"),
  // The ground a treemap's group is drawn on, under its name.
  "frame": rgb("#f1f0ec"),
  // A bullet's track, darkest furthest from its target, and the mark the
  // target is: the ink the words are set in.
  "shade-1": rgb("#c9c7bf"), "shade-2": rgb("#dddbd4"), "shade-3": rgb("#eeede8"),
  "ink": rgb("#232323"),
  // The page itself, for cutting a hole back out of a printed region — a
  // lake inside a district. Typst's polygon has no holes of its own.
  "paper": rgb("#ffffff"),
)

// A report that sets its own colours has them here in place of the house's
// series colours, first series first; the ramps and the signal colours stay.
#let palette = {
  let p = house
  for (i, c) in data.at("colors", default: ()).enumerate() {
    p.insert("series-" + str(i + 1), rgb(c))
  }
  p
}

// A tone name to a colour. An unknown one is the slot-1 blue rather than an
// error: a document that fails to typeset because a future cronos sent a
// colour name is worse than one drawn in the wrong blue.
#let tone-of(name) = {
  let base = name
  let wash = name.ends-with("-wash")
  // Softer than a tone and firmer than a wash: a sankey's bands, a
  // sunburst's outer ring — the colour of what they belong to, lighter.
  let soft = name.ends-with("-soft")
  if wash or soft { base = name.slice(0, -5) }
  let c = palette.at(base, default: palette.at("series-1"))
  if wash { c.transparentize(84%) } else if soft { c.transparentize(55%) } else { c }
}

#let chart-box = 46mm

// A label the server placed: its middle at the point, or the end its anchor
// names, and centred on the point the other way — a box of no height with
// the text aligned to its middle line, whatever size the text is set at.
// The box is wide and aligned to the anchored end, so the text runs the right
// way from the point whatever its length.
#let draw-text(m, w, h) = {
  let anchor = m.at("anchor", default: "")
  let strong = m.at("strong", default: false) == true
  let t = m.at("tone", default: "ink")
  let fill = if t == "ink" { luma(35) } else if t == "muted" { luma(125) } else if t == "white" { white } else { tone-of(t) }
  let size = m.at("size", default: 0.0)
  if size == none or size <= 0 { size = if strong { 6.5 } else { 6.0 } }
  let face(s) = text(size: s * 1pt, fill: fill, weight: if strong { "semibold" } else { "regular" })[#m.label]
  // The widest it may run. A figure in a donut's hole is set smaller until
  // it fits, rather than out over the ring.
  let most = m.at("w", default: 0.0)
  let body = if most != none and most > 0 {
    context {
      let natural = measure(face(size)).width
      if natural > most * w { face(size * most * w / natural) } else { face(size) }
    }
  } else { face(size) }
  let x = m.at("x", default: 0.0) * w
  let span = 60mm
  let (dx, al) = if anchor == "start" { (x, left) } else if anchor == "end" { (x - span, right) } else { (x - span / 2, center) }
  place(dx: dx, dy: m.at("y", default: 0.0) * h, box(width: span, height: 0pt, align(al + horizon, body)))
}

// One mark, placed in a box of width w and height h.
#let draw-mark(m, w, h) = {
  let c = tone-of(m.at("tone", default: "series-1"))
  if m.kind == "rect" {
    place(dx: m.at("x", default: 0.0) * w, dy: m.at("y", default: 0.0) * h,
      rect(width: m.at("w", default: 0.0) * w, height: m.at("h", default: 0.0) * h,
        fill: c, stroke: none, radius: 0.6pt))
  } else if m.kind == "dot" {
    // w carries the radius for a dot, so it stays round whatever the box is.
    // A glyph is drawn at the circle's area: no category looks like more.
    let r = m.at("w", default: 0.01) * w
    let (x, y) = (m.at("x", default: 0.0) * w, m.at("y", default: 0.0) * h)
    let shape = m.at("shape", default: "")
    if shape == "square" {
      let s = r * 1.7725
      place(dx: x - s / 2, dy: y - s / 2, rect(width: s, height: s, fill: c, stroke: 0.5pt + white))
    } else if shape == "diamond" {
      let a = r * 1.6
      place(polygon(fill: c, stroke: 0.5pt + white,
        (x, y - a), (x + a, y), (x, y + a), (x - a, y)))
    } else if shape == "triangle" {
      let a = r * 2.6935
      let t = a * 0.8660
      place(polygon(fill: c, stroke: 0.5pt + white,
        (x, y - t * 2 / 3), (x - a / 2, y + t / 3), (x + a / 2, y + t / 3)))
    } else {
      place(dx: x - r, dy: y - r, circle(radius: r, fill: c, stroke: 0.5pt + white))
    }
  } else if m.kind == "line" {
    // `curve`, not `path`: Typst 0.15 turned `path` into the SVG-data element
    // and an array of points is no longer what it takes.
    let pts = m.points.map(p => (p.at(0) * w, p.at(1) * h))
    // A dashed line is a reference across the plot, read against rather
    // than one of the series.
    let dash = if m.at("dash", default: false) { "dashed" } else { none }
    place(curve(stroke: (paint: c, thickness: m.at("stroke", default: 1.0) * 1pt, dash: dash),
      curve.move(pts.first()),
      ..pts.slice(1).map(p => curve.line(p))))
  } else if m.kind == "poly" {
    // A stroke around a polygon is an edge of paper: the gap that keeps two
    // slices of a pie from reading as one fill.
    let edge = m.at("stroke", default: 0.0)
    // Over a basemap a region is shaded at the screen's strength, so the
    // streets under it still read.
    let alpha = m.at("opacity", default: 0.0)
    let fill = if alpha != none and alpha > 0 and alpha < 1 { c.transparentize((1 - alpha) * 100%) } else { c }
    place(polygon(fill: fill, stroke: if edge != none and edge > 0 { edge * 1pt + white } else { none },
      ..m.points.map(p => (p.at(0) * w, p.at(1) * h))))
  } else if m.kind == "text" {
    draw-text(m, w, h)
  }
}

#let chart-keys(keys) = {
  if keys.len() == 0 { return }
  v(3pt)
  grid(columns: keys.len() * (auto,), column-gutter: 8pt,
    ..keys.map(k => [
      #let shape = k.at("shape", default: "")
      #if shape == "triangle" {
        box(width: 5pt, height: 5pt, polygon(fill: tone-of(k.tone), (2.5pt, 0pt), (5pt, 5pt), (0pt, 5pt)))
      } else {
        box(width: 5pt, height: 5pt, fill: tone-of(k.tone),
          radius: if shape == "circle" { 2.5pt } else if shape == "square" { 0pt } else { 1pt })
      }
      #h(3pt)
      #text(size: 6.5pt, fill: luma(90))[#k.label]
    ]))
}

// The scale down the left of a chart that has one. The labels are the server's
// own, so a PDF and a browser round the same number the same way.
#let chart-ticks(ticks, h, fill: luma(130), side: right) = {
  box(width: 13mm, height: h, {
    for t in ticks {
      place(dy: (1.0 - t.at) * h - 4pt, dx: if side == right { 0pt } else { 1mm },
        box(width: 12mm, align(side, text(size: 6pt, fill: fill)[#t.label])))
    }
  })
}

#let chart(c) = block(breakable: false, above: 10pt, below: 10pt, {
  let panels = list-of(c.at("panels", default: ()))
  if panels.len() > 0 {
    // Small multiples: the title once, then a small chart a series, three
    // across, each named and each on the one scale.
    text(size: 9pt, weight: "semibold")[#c.title]
    v(2pt)
    grid(columns: (1fr, 1fr, 1fr), column-gutter: 10pt, row-gutter: 2pt,
      ..panels.map(p => chart(p)))
    return
  }
  text(size: 9pt, weight: "semibold")[#c.title]
  v(4pt)
  // Defaulted, not indexed. A key absent from a newer server's payload must
  // not take the whole document down — a burst that produces no output at all
  // is worse than one chart drawn wrongly.
  let marks = list-of(c.at("marks", default: ()))
  let note = c.at("note", default: "")
  if note == none { note = "" }
  if note != "" and marks.len() == 0 {
    text(size: 8pt, fill: luma(130), style: "italic")[#note]
  } else {
    let ticks = list-of(c.at("ticks", default: ()))
    // A chart of rows asks for the height its rows need; the rest take the
    // box every chart used to.
    let asked = c.at("height", default: 0.0)
    let box-h = if asked != none and asked > 0 { asked * 1mm } else { chart-box }
    // The scale along the bottom and a second one down the right, where the
    // chart has them: without them a printed line chart was a line nobody
    // could say the months of, and a combo's second measure was read against
    // nothing.
    let xticks = list-of(c.at("xTicks", default: ()))
    let ticks2 = list-of(c.at("ticks2", default: ()))
    let tone2 = c.at("tone2", default: "")
    if tone2 == none { tone2 = "" }
    let columns = (if ticks.len() > 0 { (13mm,) } else { () }) + (1fr,) + (if ticks2.len() > 0 { (13mm,) } else { () })
    grid(columns: columns,
      ..(if ticks.len() > 0 { (chart-ticks(ticks, box-h),) } else { () }),
      block(width: 100%, {
        // `layout`, not `measure`. Every mark is a fraction of the box, and
        // the box is a fraction of whatever width the page and its margins
        // leave — which only `layout` knows. `measure` evaluates its content in
        // isolation, where `100%` has no base to be a percentage of, so it
        // answered zero and every mark was drawn zero wide: a PDF with titles,
        // a legend, and no chart.
        layout(size => {
          // A circular chart takes a square box, centred. Scaling its points
          // by the full width would draw a pie as an ellipse, and an ellipse
          // encodes a direction the data does not have.
          let square = c.at("square", default: false) == true
          // A map takes its own proportions, as wide as the page allows and
          // no taller than the box: stretched to fit, a country is a
          // different shape and every distance on it is wrong.
          let aspect = c.at("aspect", default: 0.0)
          if aspect == none { aspect = 0.0 }
          let bw = if square { chart-box } else if aspect > 0 {
            calc.min(size.width, box-h * aspect)
          } else { size.width }
          let bh = if aspect > 0 { bw / aspect } else { box-h }
          let dx = if square { (size.width - chart-box) / 2 } else { (size.width - bw) / 2 }
          // As tall as what is drawn: a wide map is shorter than the box it
          // asked for, and the page should not keep the difference blank.
          block(width: size.width, height: bh + (if xticks.len() > 0 { 11pt } else { 0pt }), place(dx: dx, {
            // A map's basemap, where the deployment may print one: behind
            // everything, filling the box the marks are placed in.
            let backdrop = c.at("backdropFile", default: none)
            if backdrop != none and backdrop != "" {
              place(image(backdrop, width: bw, height: bh, fit: "stretch"))
            }
            // A faint rule at each tick, behind the marks, to measure against.
            for t in ticks {
              place(dy: (1.0 - t.at) * bh, line(length: bw, stroke: 0.3pt + luma(222)))
            }
            for m in marks { draw-mark(m, bw, bh) }
            for t in xticks {
              place(dx: t.at * bw - 15mm, dy: bh + 3pt,
                box(width: 30mm, align(center, text(size: 6pt, fill: luma(120))[#t.label])))
            }
          }))
        })
      }),
      ..(if ticks2.len() > 0 {
        (chart-ticks(ticks2, box-h, fill: if tone2 != "" { tone-of(tone2) } else { luma(130) }, side: left),)
      } else { () }))
    chart-keys(list-of(c.at("keys", default: ())))
    if note != "" {
      v(2pt)
      text(size: 7pt, fill: luma(110))[#note]
    }
  }
})

#for c in list-of(data.at("charts", default: ())) { chart(c) }

// A layout of charts and no table is a dashboard on paper, and a legitimate
// paginated output. The statement below is skipped rather than typeset empty.
#for (i, g) in list-of(data.at("groups", default: ())).enumerate() {
  if i > 0 { pagebreak() }

  [#metadata(g.label) <stmt-start>]

  block(above: 0pt, below: 14pt)[
    #text(size: 16pt, weight: "bold")[#data.title]
    #v(2pt)
    #text(size: 9pt, fill: luma(90))[#data.period]
  ]

  bill-to(g)
  v(14pt)

  set text(size: table-size)
  table(
    columns: col-width,
    align: col-align,
    fill: (_, row) => if row == 0 { luma(242) },

    // repeat: true is the default; it is written out because it is the line
    // that stops a statement losing its column headings on page two, and a
    // silent default is a poor guard for something that matters that much.
    table.header(repeat: true, ..columns.map(c => text(
      size: 8pt, weight: "semibold", fill: luma(80), upper(c.label)))),

    table.hline(stroke: 0.5pt + luma(180)),
    ..g.rows.enumerate().map(((ri, row)) =>
      row.enumerate().map(((ci, cell)) => cell-of(columns.at(ci), ri, cell))).flatten(),
    table.hline(stroke: 0.5pt + luma(180)),
    ..subtotal-row(g),
  )

  [#metadata(g.label) <stmt-end>]
}
