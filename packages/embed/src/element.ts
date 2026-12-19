import { Client } from './client'
import { css, drawBlock, el, fill, filterBar, unaffectedNote } from '@cronos/charts'
import type { Block, FilterDef, FilterValues, GeoMap, MapViewAsk, MarkRows, ReportPayload, RowsAsk } from '@cronos/charts'

/*
 * Nothing here runs at import time.
 *
 * A React host is usually a React *framework* host — Next.js, Remix — and the
 * module graph is evaluated on a server where there is no HTMLElement and no
 * CSSStyleSheet. `class X extends undefined` throws while the page is being
 * rendered, so importing this package would break a route that had not even
 * mounted the component yet. The stand-in below is never instantiated;
 * registration is guarded separately.
 */
const Base: typeof HTMLElement =
  typeof HTMLElement === 'undefined'
    ? (class {} as unknown as typeof HTMLElement)
    : HTMLElement

/** Constructed once and adopted by every instance, rather than parsed per element. */
let sheet: CSSStyleSheet | undefined
function styles(): CSSStyleSheet {
  if (!sheet) {
    sheet = new CSSStyleSheet()
    sheet.replaceSync(css())
  }
  return sheet
}

/**
 * `<cronos-report endpoint token report>`.
 *
 * A custom element rather than an iframe. An iframe is the easy isolation, but
 * it cannot size itself to its content, it cannot inherit a host's theme, and
 * it makes every report a scrollbar inside a page. A shadow root gives the
 * same style isolation with none of that.
 */
export class CronosReport extends Base {
  static observedAttributes = ['endpoint', 'token', 'report', 'controls']

  #root = this.attachShadow({ mode: 'open' })
  #bar = el('div', { class: 'bar' })
  #body = el('div', { class: 'grid', part: 'grid' })
  #filters: FilterValues = {}
  #filterKey = '{}'
  #inflight: AbortController | null = null
  /** Connected is tracked so an attribute set before insertion does not fetch. */
  #live = false
  /** The tag of what is on screen, and when to ask again; see #again. */
  #tag: string | null = null
  #timer: ReturnType<typeof setTimeout> | undefined
  /** Seconds between checks, from the report; none from a server that sends none. */
  #every = 0

  connectedCallback() {
    this.#root.adoptedStyleSheets = [styles()]
    fill(this.#root, this.#bar, this.#body)
    this.#live = true
    void this.load()
  }

  disconnectedCallback() {
    this.#live = false
    // A report removed mid-request must not resolve into a detached tree, and
    // must not hold the connection open on a page that has moved on.
    this.#inflight?.abort()
    clearTimeout(this.#timer)
  }

  attributeChangedCallback() {
    if (this.#live) void this.load()
  }

  /**
   * The filters to apply. Assigning reloads.
   *
   * A property and not an attribute: filters are structured, and serialising
   * them through an attribute would invite a host page to build that string
   * themselves.
   */
  get filters(): FilterValues {
    return this.#filters
  }

  set filters(next: FilterValues) {
    /* Compared by value, not identity. Every framework re-creates an inline
       object on each render — `filters={{ status: … }}` in React,
       `:filters="{ … }"` in Vue — so an identity check here would refetch on
       every keystroke elsewhere on the host's page, forever. Use load() to
       force a refresh. */
    const key = JSON.stringify(next ?? {})
    if (key === this.#filterKey) return
    this.#filterKey = key
    this.#filters = next ?? {}
    if (this.#live) void this.load()
  }

  async load(quiet = false): Promise<void> {
    const endpoint = this.getAttribute('endpoint')
    const token = this.getAttribute('token')
    const report = this.getAttribute('report')
    if (!endpoint || !token || !report) {
      return this.#say('Set endpoint, token and report.', true)
    }

    // One request at a time. Filters change faster than a report loads, and a
    // slow earlier response landing after a fast later one shows the wrong
    // numbers with nothing on screen saying so.
    this.#inflight?.abort()
    const run = new AbortController()
    this.#inflight = run

    clearTimeout(this.#timer)
    if (!quiet) {
      this.#tag = null
      this.#say('Loading…', false)
    }
    try {
      const got = await new Client(endpoint, token)
        .report(report, this.#filters, run.signal, quiet ? this.#tag ?? undefined : undefined)
      if (run.signal.aborted) return
      if (got.payload) {
        this.#every = got.payload.live ?? 0
        this.#tag = got.tag
        this.#render(got.payload, quiet)
        this.dispatchEvent(new CustomEvent('cronos:load', { detail: { report } }))
      }
    } catch (err) {
      if (run.signal.aborted) return
      // A screen already showing the report keeps it when an update fails —
      // a network blink should not turn a wall dashboard into an error.
      if (!quiet) {
        const text = err instanceof Error ? err.message : 'The report could not be loaded.'
        this.#say(text, true)
        this.dispatchEvent(new CustomEvent('cronos:error', { detail: { message: text } }))
      }
    }
    this.#again(this.#every)
  }

  /**
   * Live: asks again on the report's interval and redraws only when the
   * figures changed. Spread by a tenth either way so a room of screens does
   * not ask on the same second, and paused while the page is hidden.
   */
  #again(seconds: number) {
    if (!this.#live || seconds <= 0 || this.getAttribute('live') === 'off') return
    this.#timer = setTimeout(() => {
      if (this.getAttribute('live') === 'off') return
      if (!document.hidden) return void this.load(true)
      document.addEventListener('visibilitychange', () => { if (this.#live) void this.load(true) }, { once: true })
    }, seconds * 1000 * (0.9 + Math.random() * 0.2))
  }

  /* `quiet` is a live screen redrawing figures that changed while somebody
     watched it: drawn in place, rather than every chart arriving again on a
     wall dashboard every few seconds. */
  #render(payload: ReportPayload, quiet = false) {
    const filters = payload.filters ?? []
    /* The report format has always described these as controls on a filter
       bar; nothing drew one, so every host page built its own. It is drawn
       here now, and `controls="none"` is how a host that already has its own
       keeps driving `.filters` without getting a second set. */
    const bar = this.getAttribute('controls') === 'none'
      ? null
      : filterBar(filters, this.#filters, (next) => { this.filters = next })
    fill(this.#bar, ...(bar ? [bar] : []))
    fill(this.#body, ...payload.blocks.map((b) => this.#block(b, filters, quiet, payload.colors)))
  }

  /* Drawn by @cronos/charts, which the portal draws with too. There were
     three renderers of this payload and the portal's drew one chart type out
     of fourteen; two implementations of the same switch is how that happens. */
  #block(b: Block, filters: FilterDef[], still: boolean, colors?: string[]): HTMLElement {
    const node = drawBlock(b, {
      still,
      colors,
      mapView: (ask, signal) => this.#mapView(ask, signal),
      // A region clicked, or a map's view: set as if the filter bar had set
      // it, and told to the host page, which may keep its own controls.
      filter: (name, value) => this.#setFilter(name, value),
      rows: (ask, signal) => this.#rows(ask, signal),
    })
    const note = unaffectedNote(b.coverage, filters)
    if (note) node.append(note)
    return node
  }

  /* A large map asks for the part a reader has in view, with this element's
     own token and filters: the renderer never holds a credential. Filters as
     they are now, which are the ones the map on screen was rendered with — a
     change to them reloads the report and replaces the map. */
  #mapView(ask: MapViewAsk, signal: AbortSignal): Promise<GeoMap> {
    const endpoint = this.getAttribute('endpoint')
    const token = this.getAttribute('token')
    const report = this.getAttribute('report')
    if (!endpoint || !token || !report) return Promise.reject(new Error('Not configured'))
    return new Client(endpoint, token).mapView(report, ask, this.#filters, signal)
  }

  /* The rows behind a mark, with this element's own token and filters. */
  #rows(ask: RowsAsk, signal: AbortSignal): Promise<MarkRows> {
    const endpoint = this.getAttribute('endpoint')
    const token = this.getAttribute('token')
    const report = this.getAttribute('report')
    if (!endpoint || !token || !report) return Promise.reject(new Error('Not configured'))
    return new Client(endpoint, token).rows(report, ask, this.#filters, signal)
  }

  #setFilter(name: string, value: FilterValues[string] | null) {
    const next = { ...this.#filters }
    if (value) next[name] = value
    else delete next[name]
    this.filters = next
    this.dispatchEvent(new CustomEvent('cronos:filter', { detail: { name, value, filters: next } }))
  }

  #say(text: string, isError: boolean) {
    fill(this.#body, el('p', { class: isError ? 'msg err' : 'msg', part: 'message' }, text))
  }
}
