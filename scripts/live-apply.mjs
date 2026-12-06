// Drives the Performance page's Apply, and its before and after, for
// scripts/live-apply.sh. STEP=apply runs the Postgres fix from the drawer;
// STEP=after reads the result.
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

  if (process.env.STEP === 'apply') {
    await page.getByTestId('performance-groups').waitFor()
    const group = page.getByTestId('performance-group').filter({ hasText: 'Postgres' })
    await group.getByTestId('recommendation').filter({ hasText: 'sku' }).getByTestId('show-fix').click()
    const drawer = page.getByTestId('fix-drawer')
    await drawer.getByTestId('fix-tab-fix').click()
    await drawer.getByTestId('fix-apply').click()
    must(/audit log/.test(await drawer.getByTestId('fix-confirm').innerText()), 'Apply asks first')
    await page.screenshot({ path: `${shots}/apply-confirm.png` })
    await drawer.getByTestId('fix-run').click()
    await drawer.getByTestId('fix-made').waitFor()
    await page.keyboard.press('Escape')
    await page.getByTestId('applied-fix').first().waitFor()
  } else {
    const row = page.getByTestId('applied-fix').filter({ hasText: 'run by Cronos' }).filter({ hasText: 'cronos_test' })
    await row.waitFor()
    const text = await row.getByTestId('applied-measure').innerText()
    must(/p95 .+ → .+ over 6 runs/.test(text), `want the before and after, got ${text}`)
    await page.screenshot({ path: `${shots}/apply-after.png`, fullPage: true })
  }
} finally {
  await browser.close()
}
