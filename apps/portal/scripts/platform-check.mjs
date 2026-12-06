/* PWA installability, the row worker, and mobile layout. */
import { chromium, devices } from 'playwright'
import { readFileSync } from 'node:fs'

const B = process.env.BASE ?? 'http://localhost:5173'
const b = await chromium.launch({ channel: 'chrome', args: ['--no-sandbox'] })
let f = 0
const ok = (n, c) => { console.log(`  ${c ? 'ok  ' : 'FAIL'} ${n}`); if (!c) f++ }

/* -- PWA: the manifest is checked as built, not as written. --------------- */
const m = JSON.parse(readFileSync('dist/manifest.webmanifest', 'utf8'))
ok('manifest has icons at all', m.icons.length > 0)
ok('has the 192 and 512 Chrome requires for install',
  ['192x192', '512x512'].every((s) => m.icons.some((i) => i.sizes === s)))
ok('has a maskable icon so Android does not crop the mark',
  m.icons.some((i) => i.purpose === 'maskable'))
ok('declares start_url, scope and standalone display',
  !!m.start_url && !!m.scope && m.display === 'standalone')

/* -- Worker --------------------------------------------------------------- */
const desktop = await (await b.newContext({ viewport: { width: 1500, height: 1000 } })).newPage()
const workers = []
desktop.on('worker', (w) => workers.push(w.url()))
const errs = []
desktop.on('pageerror', (e) => errs.push(String(e)))
await desktop.goto(`${B}/reports/monthly-invoice-statement`, { waitUntil: 'domcontentloaded' })
await desktop.waitForSelector('[data-testid=row-meta]')
await desktop.waitForTimeout(1200)
ok('a row worker is spawned', workers.length >= 1)
const meta = await desktop.locator('[data-testid=row-meta]').innerText()
ok(`filtering is reported as off the main thread (${meta.replace(/\s+/g, ' ')})`,
  meta.includes('off the main thread'))
ok('aggregates cover the whole set, not the page',
  meta.includes('4,000'))

// Filtering keeps the main thread answering.
await desktop.click('[data-testid=filter-toggle]')
await desktop.click('text=+ Add condition')
await desktop.waitForTimeout(400)
const before = Date.now()
await desktop.click('button:has-text("Apply filters")').catch(() => {})
await desktop.evaluate(() => document.body.offsetWidth)   // a main-thread round trip
ok('the main thread answers during a filter', Date.now() - before < 3000)

/* -- Mobile --------------------------------------------------------------- */
const phone = await (await b.newContext({ ...devices['iPhone 14'] })).newPage()
for (const [path, name] of [['/', 'reports'], ['/data', 'data'], ['/settings', 'settings'],
                            ['/reports/monthly-invoice-statement', 'a report'],
                            ['/reports/new', 'the editor'], ['/account', 'account']]) {
  await phone.goto(B + path, { waitUntil: 'domcontentloaded' })
  await phone.waitForTimeout(600)
  const w = await phone.evaluate(() => document.documentElement.scrollWidth)
  ok(`${name} fits a 390px screen (${w}px)`, w <= 390)
}
/* The switchers on a phone: both in the header, the project named in full,
   and their menus inside the screen rather than hanging off its left edge. */
await phone.goto(B + '/', { waitUntil: 'domcontentloaded' })
await phone.waitForSelector('[data-testid=workspace-trigger]')
ok('the project is named in the header on a phone',
  (await phone.locator('[data-testid=workspace-trigger]').innerText()).includes('Finance'))
for (const [trigger, item, name] of [['org-trigger', 'org-item', 'organization'],
                                     ['workspace-trigger', 'workspace-item', 'project']]) {
  await phone.click(`[data-testid=${trigger}]`)
  await phone.waitForSelector(`[data-testid=${item}]`)
  const box = await phone.locator(`[data-testid=${item}]`).first().evaluate((el) => {
    const r = el.closest('[role=menu]').getBoundingClientRect()
    return { left: r.left, right: r.right }
  })
  ok(`the ${name} menu fits the screen (${Math.round(box.left)}–${Math.round(box.right)})`,
    box.left >= 0 && box.right <= 390)
  await phone.keyboard.press('Escape')
}

/* The rail is a drawer below md: content starts under the header, not under
   400px of navigation. */
await phone.goto(B + '/', { waitUntil: 'domcontentloaded' })
await phone.waitForSelector('[data-testid=drawer-toggle]')
const drawer = () => phone.getAttribute('[data-testid=sidebar]', 'data-drawer')
ok('the rail starts closed on a phone', await drawer() === 'closed')
ok('a closed drawer is not reachable by keyboard or screen reader',
  !(await phone.locator('[data-testid=sidebar]').isVisible()))

const top = await phone.locator('h1').first().boundingBox()
ok(`content starts near the top (${Math.round(top.y)}px, was ~640)`, top.y < 260)

await phone.click('[data-testid=drawer-toggle]')
await phone.waitForTimeout(350)
ok('the toggle opens the drawer', await drawer() === 'open')
ok('the open drawer shows labels, not bare icons',
  await phone.locator('[data-testid=sidebar] a:has-text("Schedules")').isVisible())

/* Beside the drawer, not at the scrim's centre — the scrim spans the viewport
   and the drawer sits on top of its left third, so the centre is a nav link. */
await phone.mouse.click(370, 500)
await phone.waitForTimeout(350)
ok('tapping outside closes it', await drawer() === 'closed')

await phone.click('[data-testid=drawer-toggle]')
await phone.waitForTimeout(300)
await phone.keyboard.press('Escape')
await phone.waitForTimeout(300)
ok('Escape closes it', await drawer() === 'closed')

await phone.click('[data-testid=drawer-toggle]')
await phone.waitForTimeout(300)
await phone.click('[data-testid=sidebar] a:has-text("Data")')
await phone.waitForTimeout(500)
ok('choosing a destination closes it', await drawer() === 'closed')
ok('and the destination is what you see', phone.url().endsWith('/data'))

console.log(errs.length ? '\nERRORS:\n' + errs.join('\n') : '\nno page errors')
console.log(f ? `${f} failed` : 'all passed')
await b.close()
process.exit(f ? 1 : 0)
