/*
 * Share › Embed in an app, against a real cronosd.
 *
 * The tab is copy and paste, so the check is too: it copies the "Web page"
 * snippets out of the portal, pastes them into a blank page on another origin,
 * and asserts that page shows the report with the customer's own rows. A
 * snippet that reads well and does not run is the failure this catches.
 */
import { chromium } from 'playwright'

const B = process.env.BASE ?? 'http://localhost:5175'
const API = process.env.API ?? 'http://localhost:8795'
const EMBED = process.env.EMBED_TOKEN // an embed token for customer c-1
const SHOT = process.env.SHOT
const browser = await chromium.launch({
  ...(process.env.CHROMIUM_PATH ? { executablePath: process.env.CHROMIUM_PATH } : { channel: 'chrome' }),
  args: ['--no-sandbox'],
})
const ctx = await browser.newContext({ viewport: { width: 1280, height: 1400 }, deviceScaleFactor: SHOT ? 2 : 1 })
await ctx.grantPermissions(['clipboard-read', 'clipboard-write'], { origin: B })
const page = await ctx.newPage()
let fails = 0
const ok = (name, cond) => { console.log(`  ${cond ? 'ok  ' : 'FAIL'} ${name}`); if (!cond) fails++ }
const errors = []
page.on('pageerror', (e) => errors.push(String(e)))

/* Signed in for real, so the organisation and project are the session's. */
await page.goto(B, { waitUntil: 'domcontentloaded' })
await page.fill('input[type=email]', 'dewi@acme.example')
await page.fill('input[type=password]', 'correct horse battery staple')
await page.click('[data-testid=sign-in] button[type=submit]')
await page.waitForURL((u) => !u.pathname.includes('sign-in'), { timeout: 15000 }).catch(() => {})
await page.waitForTimeout(500)
await page.goto(`${B}/reports/billing-summary`, { waitUntil: 'domcontentloaded' })
await page.locator('[data-testid=share-button]').click()
await page.locator('[data-testid=share-tab-embed]').click()
const panel = page.locator('[data-testid=embed-panel]')
await panel.waitFor()

const codes = async () => (await panel.locator('[data-testid=embed-code]').allInnerTexts()).join('\n')

/* Flutter first, because it is the default, with Auto chosen. */
let code = await codes()
ok('opens on Flutter, three steps', await panel.locator('[data-testid=embed-step]').count() === 3)
ok('the report and this server are filled in',
  code.includes(`endpoint: Uri.parse('${API}'),`) && code.includes("report: 'billing-summary',"))
ok('auto is the default renderer', code.includes('renderer: CronosRenderer.auto,'))
await panel.locator('[data-testid=embed-renderer-native]').click()
ok('choosing Native changes the snippet', (await codes()).includes('renderer: CronosRenderer.native,'))
ok('and says what native means',
  (await panel.locator('[data-testid=embed-renderer-hint]').innerText()).includes('Drawn by Flutter'))
if (SHOT) await page.locator('[data-testid=share-panel]').screenshot({ path: `${SHOT}/embed-flutter.png` })

await panel.locator('[data-testid=embed-target-react]').click()
code = await codes()
ok('React uses tokenProvider', code.includes('tokenProvider={() =>') && code.includes(`endpoint="${API}"`))
ok('no renderer picker outside Flutter', await panel.locator('[data-testid=embed-renderer-auto]').count() === 0)

await panel.locator('[data-testid=embed-target-backend]').click()
code = await codes()
ok('the backend recipe names this organisation and project',
  code.includes("org: 'acme',") && code.includes("project: 'finance',"))
if (SHOT) await panel.screenshot({ path: `${SHOT}/embed-backend.png` })

/* Copy the web page's two snippets the way a developer would: the buttons. */
await panel.locator('[data-testid=embed-target-web]').click()
const copied = []
for (const i of [0, 1]) {
  await panel.locator('[data-testid=embed-copy]').nth(i).click()
  copied.push(await page.evaluate(() => navigator.clipboard.readText()))
}
ok('copy says it copied', (await panel.locator('[data-testid=embed-copy]').nth(1).innerText()) === 'Copied')
ok('the script tag loads the element from this server',
  copied[0] === `<script type="module" src="${API}/v1/embed/cronos-embed.js"></script>`)
if (SHOT) await panel.screenshot({ path: `${SHOT}/embed-web.png` })

/* Paste them into somebody else's page, on another origin, as they are. The
   host's token route is the one thing the developer writes, so it is the one
   thing stood in for: it answers with a token for customer c-1. */
const HOST_PORT = Number(process.env.HOST_PORT ?? 5176)
const hostApp = Bun.serve({
  port: HOST_PORT,
  fetch(req) {
    const { pathname } = new URL(req.url)
    if (pathname === '/api/report-token' && req.method === 'POST') {
      return Response.json({ token: EMBED, expiresAt: Date.now() + 15 * 60_000 })
    }
    return new Response(
      `<!doctype html><html><head><meta charset="utf-8"><title>Host app</title></head>` +
      `<body style="font-family:system-ui;margin:24px">${copied.join('\n')}</body></html>`,
      { headers: { 'content-type': 'text/html; charset=utf-8' } })
  },
})
const host = await ctx.newPage()
host.on('pageerror', (e) => errors.push(String(e)))
host.on('console', (m) => m.type() === 'error' && errors.push(m.text()))
await host.goto(`http://localhost:${HOST_PORT}/`)
/* Read the element's own shadow root rather than wait for its load event: the
   snippet may well have finished before a listener could be added. */
const shown = () => host.evaluate(() => document.querySelector('cronos-report')?.shadowRoot?.textContent ?? '')
await host.waitForFunction(() => /\d,\d{3}\.\d{2}/.test(
  document.querySelector('cronos-report')?.shadowRoot?.textContent ?? ''), null, { timeout: 15000 }).catch(() => {})
const text = await shown()
ok('the pasted page shows the report', /\d,\d{3}\.\d{2}/.test(text))
ok('with customer c-1’s rows and no one else’s', text.includes('60,171.25') && !text.includes('78,950.25'))

if (SHOT) await host.screenshot({ path: `${SHOT}/embed-host.png`, fullPage: true })
hostApp.stop(true)
ok(`no page errors${errors.length ? `: ${errors.join(' | ')}` : ''}`, errors.length === 0)
await browser.close()
console.log(fails ? `\n${fails} failed` : '\nall passed')
process.exit(fails ? 1 : 0)
