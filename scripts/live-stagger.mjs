// Opens the stagger recommendation on the Performance page, for
// scripts/live-stagger.sh: its new times, and recording the change by hand.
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
  await page.getByTestId('performance-groups').waitFor()
  const rec = page.getByTestId('recommendation').filter({ hasText: 'Stagger 3 schedules' })
  await rec.getByTestId('show-fix').click()
  const drawer = page.getByTestId('fix-drawer')
  await drawer.getByTestId('fix-tab-fix').click()
  const moves = drawer.getByTestId('fix-move')
  must(await moves.count() === 3, `want three schedules, got ${await moves.count()}`)
  const to = await drawer.getByTestId('fix-move-to').allInnerTexts()
  must(to.join('|') === 'keeps its time|5 6 * * *|10 6 * * *', `new times: ${to.join('|')}`)
  must((await drawer.getByTestId('fix-apply').count()) === 0, 'Cronos offered to run a schedule change')
  await page.screenshot({ path: `${shots}/stagger-fix.png` })
  await drawer.getByTestId('fix-by-hand').click()
  await drawer.getByTestId('fix-made').waitFor({ timeout: 10000 }).catch(async (e) => {
    throw new Error(`${e.message}\n${await drawer.innerText()}`)
  })
} finally {
  await browser.close()
}
