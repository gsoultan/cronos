/*
 * /v1/embed/frame against the real server, the way a native app uses it.
 *
 * A WebView is a browser with a bridge: the app runs JavaScript in the page
 * and the page posts strings to a channel the app named. Here the browser plays
 * the WebView and an init script plays the app's channel, CronosHost, so what
 * is under test is the page cronosd serves and the element it loads — not a
 * stand-in for either.
 *
 * Started by scripts/live-frame.sh, which builds cronosd and mints the tokens.
 */
import { chromium } from 'playwright'

const API = process.env.CRONOS_BASE
const TOKEN = process.env.CRONOS_TOKEN
const TOKEN_C2 = process.env.CRONOS_TOKEN_C2
const SHOTS = process.env.LIVE_SHOTS

if (!API || !TOKEN) {
  console.error('run this through scripts/live-frame.sh')
  process.exit(2)
}

/* Chrome, as the other live checks use; CHROMIUM_PATH for a machine without it. */
const browser = await chromium.launch(process.env.CHROMIUM_PATH
  ? { executablePath: process.env.CHROMIUM_PATH, args: ['--no-sandbox'] }
  : { channel: 'chrome', args: ['--no-sandbox'] })
process.on('exit', () => browser.close())
const tab = await browser.newPage({ viewport: { width: 390, height: 844 }, deviceScaleFactor: 2 })
let fails = 0
const ok = (name, cond) => { console.log(`  ${cond ? 'ok  ' : 'FAIL'} ${name}`); if (!cond) fails++ }

/* The app's side of the bridge: what webview_flutter's JavaScriptChannel,
   WKScriptMessageHandler or addJavascriptInterface puts on window. */
await tab.addInitScript(() => {
  window.__heard = []
  window.CronosHost = { postMessage: (m) => window.__heard.push(JSON.parse(m)) }
})
const heard = (type) => tab.evaluate((t) => window.__heard.filter((m) => m.type === t), type)
const waitFor = (type, n = 1) => tab.waitForFunction(
  ([t, k]) => window.__heard.filter((m) => m.type === t).length >= k, [type, n], { timeout: 15000 })
const text = () => tab.evaluate(() => document.querySelector('cronos-report').shadowRoot.textContent)

const res = await tab.goto(`${API}/v1/embed/frame`)
await waitFor('ready')
ok('the page says it is ready before the app has given it anything', (await heard('ready')).length === 1)
ok('the URL carries no token', !tab.url().includes('v1.'))

/* -- Opened through the bridge -------------------------------------------- */
await tab.evaluate((t) => window.cronosFrame.open({
  report: 'billing-summary', token: t,
  filters: { period: { op: 'between', values: ['2026-01-01', '2026-12-31'] } },
}), TOKEN)
await waitFor('load')
ok('the report draws cronos-computed numbers (60,171.25)', (await text()).includes('60,171.25'))
ok('load reaches the app, naming the report', (await heard('load'))[0]?.report === 'billing-summary')
await waitFor('height')
const heights = await heard('height')
ok('the app hears the content height, to size its widget', heights.at(-1).height > 400)
if (SHOTS) await tab.screenshot({ path: `${SHOTS}/frame-c1.png`, fullPage: true })

/* -- Same origin, so no CORS entry ---------------------------------------- */
const calls = await tab.evaluate(() => performance.getEntriesByType('resource').map((e) => e.name))
ok('the element and the report came from cronosd itself',
  calls.filter((u) => u.includes('/v1/')).every((u) => u.startsWith(API)))

/* -- A new token, a new customer ------------------------------------------ */
await tab.evaluate((t) => window.cronosFrame.setToken(t), TOKEN_C2)
await tab.waitForFunction(() => document.querySelector('cronos-report').shadowRoot.textContent.includes('78,950.25'),
  null, { timeout: 15000 })
const second = await text()
ok('setToken shows the other customer\'s rows (78,950.25)', second.includes('78,950.25'))
ok('and never the first customer\'s', !second.includes('60,171.25'))

/* -- Filters from the app ------------------------------------------------- */
const loads = (await heard('load')).length
await tab.evaluate(() => window.cronosFrame.setFilters({ period: { op: 'between', values: ['2026-07-01', '2026-07-31'] } }))
await waitFor('load', loads + 1)
ok('setFilters reloads the report', !(await text()).includes('78,950.25'))

/* -- Errors reach the app ------------------------------------------------- */
await tab.evaluate(() => window.cronosFrame.setToken('v1.bm9wZQ.bm9wZQ'))
await waitFor('error')
ok('a refused token reaches the app in the server\'s words',
  (await heard('error'))[0].message.includes('no longer valid'))

/* -- Never a frame -------------------------------------------------------- */
ok('served with a policy that forbids framing',
  (await res.allHeaders())['content-security-policy'].includes("frame-ancestors 'none'"))
const host = await browser.newPage()
await host.setContent(`<iframe src="${API}/v1/embed/frame"></iframe>`)
await host.waitForTimeout(1500)
const framed = host.frames().find((f) => f.url().includes('/v1/embed/frame'))
const inside = framed ? await framed.evaluate(() => typeof window.cronosFrame).catch(() => 'blocked') : 'blocked'
ok('a browser page that frames it gets nothing', inside !== 'object')

console.log(fails ? `\n${fails} failed` : '\nall passed')
await browser.close()
process.exit(fails ? 1 : 0)
