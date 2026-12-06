// Drives the organization's Performance page in a real browser, signed in as
// its owner, for scripts/live-org-performance.sh.
import { createRequire } from 'node:module'
import { readFileSync } from 'node:fs'

const require = createRequire(import.meta.url)
const { chromium } = require('playwright')
const session = JSON.parse(readFileSync(process.env.SESSION, 'utf8'))
const base = `http://localhost:${process.env.WEB}`
const shots = process.env.SHOTS

function must(cond, what) { if (!cond) throw new Error(what) }

const browser = await chromium.launch()
try {
  const page = await browser.newPage({ viewport: { width: 1440, height: 1000 }, deviceScaleFactor: 2 })
  await page.addInitScript(([t, u]) => {
    localStorage.setItem('cronos.token', t)
    localStorage.setItem('cronos.user', u)
  }, [session.token, JSON.stringify(session.user)])

  await page.goto(`${base}/`)
  await page.getByRole('link', { name: 'Performance' }).click()
  await page.getByTestId('performance-groups').waitFor()
  must(page.url().endsWith('/org/performance'), `the menu went to ${page.url()}`)

  const groups = page.getByTestId('performance-group')
  must(await groups.count() >= 2, 'want a group for each database')
  const text = await page.getByTestId('performance-groups').innerText()
  must(/finance/.test(text) && /sales/.test(text) && /portal/.test(text), 'every project is on the page')
  must(/Postgres · /.test(text) && /MySQL · /.test(text), 'each group names its database')
  must(!/password|@/.test(text), 'an address carried a credential')
  const shared = groups.filter({ hasText: 'Postgres' })
  must(await shared.getByTestId('recommendation').filter({ hasText: 'sku' }).count() === 1,
    'the shared database has one index on sku, not one per project')
  await page.screenshot({ path: `${shots}/performance-org.png`, fullPage: true })

  await shared.getByTestId('recommendation').filter({ hasText: 'sku' }).getByTestId('show-fix').click()
  const drawer = page.getByTestId('fix-drawer')
  await drawer.waitFor()
  must(/fix=/.test(page.url()), 'the open fix has an address')
  await drawer.getByTestId('fix-plan').getByTestId('plan-full').first().waitFor()
  must(/Seq Scan/.test(await drawer.getByTestId('plan-full').first().innerText()), 'the full scan is the marked line')
  must(await drawer.getByTestId('fix-checks').locator('li').count() >= 3, 'the checks are listed')
  await page.screenshot({ path: `${shots}/performance-evidence.png` })

  await drawer.getByTestId('fix-tab-fix').click()
  must(/CREATE INDEX CONCURRENTLY/.test(await drawer.getByTestId('fix-sql').innerText()), 'the Postgres fix is shown')
  await page.screenshot({ path: `${shots}/performance-fix.png` })

  await drawer.getByTestId('fix-tab-queries').click()
  const queries = await drawer.getByTestId('fix-queries').innerText()
  must(/finance/.test(queries) && /sales/.test(queries) && !/S-42/.test(queries), 'both projects\' queries, without values')

  await page.keyboard.press('Escape')
  await drawer.waitFor({ state: 'detached' })
  await page.getByTestId('filter-project').selectOption('portal')
  // The filter is in the address, so the list redraws after the navigation.
  await page.waitForURL(/project=portal/)
  await page.waitForFunction(() => document.querySelectorAll('[data-testid="performance-group"]').length === 1,
    null, { timeout: 5000 }).catch(() => {})
  must(await page.getByTestId('performance-group').count() === 1, 'narrowed to portal, one database is left')
  console.log('   screenshots in ' + shots)
} finally {
  await browser.close()
}
