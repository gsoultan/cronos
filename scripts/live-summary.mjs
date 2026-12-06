// The summary recommendation's drawer on the Performance page, for
// scripts/live-summary.sh.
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
  await page.goto(`${base}/org/performance`)
  if (process.env.STEP === 'after') {
    const made = page.getByTestId('applied-fix').filter({ hasText: 'Keep a summary of summary_sales by sku' })
    await made.waitFor({ timeout: 20000 })
    const text = await made.innerText()
    must(/p95 .+ → .+ over 60 runs/.test(text), `want the before and after, got ${text}`)
    await made.scrollIntoViewIfNeeded()
    await page.screenshot({ path: `${shots}/summary-after.png`, fullPage: true })
  } else {
    const row = page.getByTestId('recommendation').filter({ hasText: 'Keep a summary of summary_sales by sku' })
    await row.waitFor({ timeout: 20000 })
    await page.screenshot({ path: `${shots}/summary-list.png`, fullPage: true })

    await row.getByTestId('show-fix').click()
    const drawer = page.getByTestId('fix-drawer')
    await drawer.waitFor()
    const checks = await drawer.getByTestId('fix-checks').innerText()
    must(/Opened often/.test(checks) && /Changes slowly/.test(checks), `the checks: ${checks}`)
    await page.screenshot({ path: `${shots}/summary-evidence.png` })

    await drawer.getByTestId('fix-tab-fix').click()
    const sql = await drawer.getByTestId('fix-sql').innerText()
    must(/CREATE MATERIALIZED VIEW/.test(sql) && /REFRESH MATERIALIZED VIEW CONCURRENTLY/.test(sql), `the script: ${sql}`)
    const text = await drawer.innerText()
    must(/Script to run on/.test(text), 'a script, said so')
    must(/sum\(amount\) is sum\(amount_sum\)/.test(text), 'how the report reads it')
    must(await drawer.getByTestId('fix-apply').count() === 0, 'no Apply on a script')
    await page.screenshot({ path: `${shots}/summary-fix.png` })
    await drawer.getByTestId('fix-by-hand').click()
    await drawer.getByTestId('fix-made').waitFor()
    console.log('   screenshots in ' + shots)
  }
} finally {
  await browser.close()
}
