/**
 * A chart's entrance: its marks arrive when the reader first sees it, one after
 * another, and never again until the data changes.
 *
 * The renderers used to add an `enter` class on their first draw. That first
 * draw is at a guessed width (see frame.ts), and the real width follows a frame
 * later with fresh nodes and no class — so on every chart drawn at its real
 * size the entrance was thrown away before it was seen. And where it did
 * survive (a pie, a gauge), it played on load, for a chart three screens down.
 *
 * So the panel owns it now, not the drawing: `motion` makes the marks animate,
 * `waiting` holds them at their first frame until the panel is in view, and
 * `motion` comes off once they have arrived, so a resize redraws them in place.
 * Without an IntersectionObserver, or for a reader who asked for less motion,
 * nothing is added and the chart is simply there.
 */

/** Marks that arrive one after another, in the order they were drawn. */
const STAGGERED = '.col,.fill,.slice,.dot,.point,.bump-dot,.cell,.tree-cell,.tree-box,.square,.part,.span,.band,.candle,.box,.dumbbell-link,.flow-node'

/** The longest a chart's marks wait for the one before them, in all. */
const SPREAD = 480

/** Long enough for the slowest mark: the stagger, then the line's draw. */
const SETTLED = SPREAD + 1200

export function arrive(panel: HTMLElement): HTMLElement {
  if (typeof IntersectionObserver === 'undefined' || typeof matchMedia === 'undefined'
    || matchMedia('(prefers-reduced-motion: reduce)').matches) return panel
  panel.classList.add('motion', 'waiting')
  const seen = new IntersectionObserver((entries) => {
    if (!entries.some((e) => e.isIntersecting)) return
    seen.disconnect()
    const marks = panel.querySelectorAll<SVGElement>(STAGGERED)
    const step = Math.min(36, SPREAD / Math.max(marks.length, 1))
    marks.forEach((m, i) => m.style.setProperty('--cr-delay', `${Math.round(i * step)}ms`))
    panel.classList.remove('waiting')
    setTimeout(() => panel.classList.remove('motion'), SETTLED)
  }, { threshold: 0.15 })
  seen.observe(panel)
  return panel
}
