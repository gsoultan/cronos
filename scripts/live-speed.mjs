// The Sales report's hint and Speed panel, and a fix explained in plain
// words, for scripts/live-speed.sh.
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
  await page.goto(`${base}/reports/sales`)
  const hint = page.getByTestId('speed-hint')
  await hint.waitFor({ timeout: 20000 })
  const said = await hint.innerText()
  must(/takes 3\.\d s to open/.test(said) && /Pipeline takes 3\.\d s of it/.test(said), `the hint: ${said}`)
  await page.screenshot({ path: `${shots}/speed-hint.png` })
  await hint.getByTestId('speed-hint-open').click()
  const panel = page.getByTestId('speed-panel')
  const rows = await panel.getByTestId('speed-block').allInnerTexts()
  must(rows.length === 2 && rows[0].startsWith('Revenue') && rows[1].startsWith('Pipeline'), `blocks in the report's order: ${rows}`)
  must(/fix 1/.test(rows[0]) && !/fix/.test(rows[1]), `the fix is on Revenue: ${rows}`)
  await page.screenshot({ path: `${shots}/speed-panel.png` })

  await panel.getByTestId('speed-fix').first().click()
  const drawer = page.getByTestId('fix-drawer')
  await drawer.waitFor()
  await drawer.getByTestId('fix-explain').click()
  const plain = drawer.getByTestId('fix-plain')
  await plain.waitFor()
  must(/sorted list of SKUs/.test(await plain.innerText()), 'the paragraph')
  await page.screenshot({ path: `${shots}/speed-plain.png` })
} finally {
  await browser.close()
}
