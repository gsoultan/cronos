import { expect, test } from 'bun:test'
import { RENDERERS, TARGETS, TOKEN_ROUTE, embedSteps, type EmbedContext } from './embed'

const ctx: EmbedContext = {
  endpoint: 'https://reports.acme.com', report: 'billing-summary', org: 'acme', project: 'finance',
}
const all = (target: Parameters<typeof embedSteps>[0], renderer?: Parameters<typeof embedSteps>[2]) =>
  embedSteps(target, ctx, renderer).map((s) => s.code).join('\n')

test('every target is three steps, each with code to copy', () => {
  for (const t of TARGETS) {
    const steps = embedSteps(t.id, ctx)
    expect(steps).toHaveLength(3)
    for (const s of steps) {
      expect(s.title).not.toBe('')
      expect(s.code).not.toBe('')
    }
  }
})

/* The renderer picker is the reason the Flutter tab exists: what it shows has
   to be what the widget takes. */
test('the Flutter snippet carries the chosen renderer', () => {
  for (const r of RENDERERS) {
    expect(all('flutter', r.id)).toContain(`renderer: CronosRenderer.${r.id},`)
  }
  expect(all('flutter')).toContain("endpoint: Uri.parse('https://reports.acme.com'),")
  expect(all('flutter')).toContain("report: 'billing-summary',")
  expect(all('flutter')).toContain('path: packages/flutter')
})

test('the React snippet uses tokenProvider, not a token pasted in', () => {
  const code = all('react')
  expect(code).toContain('tokenProvider={() =>')
  expect(code).toContain(`fetch('${TOKEN_ROUTE}', { method: 'POST' })`)
  expect(code).not.toMatch(/\btoken="/)
})

test('a plain page loads the element from this server', () => {
  expect(all('web')).toContain(
    '<script type="module" src="https://reports.acme.com/v1/embed/cronos-embed.js"></script>')
  expect(all('web')).toContain('<cronos-report endpoint="https://reports.acme.com" report="billing-summary">')
})

test('the backend recipe names this report, project and organisation', () => {
  const code = all('backend')
  expect(code).toContain("org: 'acme',")
  expect(code).toContain("project: 'finance',")
  expect(code).toContain("report: 'billing-summary',")
})

/* No recipe ever hands a page the key that decides whose rows it sees. */
test('no snippet puts the embed key anywhere but the backend', () => {
  for (const t of TARGETS.filter((x) => x.id !== 'backend')) {
    expect(all(t.id)).not.toContain('CRONOS_EMBED_KEY')
  }
})

test('a name with a quote in it cannot break out of the snippet', () => {
  const odd = { ...ctx, report: `it's"<x>` }
  const flutter = embedSteps('flutter', odd).map((s) => s.code).join('\n')
  expect(flutter).toContain(`report: 'it\\'s"<x>',`)
  const web = embedSteps('web', odd).map((s) => s.code).join('\n')
  expect(web).toContain('report="it\'s&quot;<x>"')
})
