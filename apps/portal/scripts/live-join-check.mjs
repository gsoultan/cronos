/*
 * Joining a project in another organization from an invitation, with the
 * password the account already has.
 *
 * Started by scripts/live-join.sh, which invites dewi@globex.example (an
 * account in globex) to acme/finance and hands over the secret from the email.
 */
import { chromium } from 'playwright'

const B = process.env.BASE ?? 'http://localhost:5176'
const SECRET = process.env.SECRET
const SHOTS = process.env.SHOTS
const browser = await chromium.launch({ channel: 'chrome', args: ['--no-sandbox'] })
let fails = 0
const ok = (name, cond) => { console.log(`  ${cond ? 'ok  ' : 'FAIL'} ${name}`); if (!cond) fails++ }

const page = await (await browser.newContext({
  viewport: { width: 1280, height: 860 }, deviceScaleFactor: 2,
})).newPage()
await page.goto(`${B}/invitation#secret=${SECRET}`, { waitUntil: 'domcontentloaded' })
await page.locator('[data-testid=join-invitation]').waitFor({ timeout: 20000 })
const card = await page.locator('[data-testid=join-invitation]').innerText()
ok('the page offers to join rather than to choose a password',
  /Join finance/.test(card) && /already have an account/.test(card) &&
  await page.locator('text=Password again').count() === 0)
ok('it says which organization', card.includes('acme'))
ok('the secret is gone from the address bar', !page.url().includes('secret'))
if (SHOTS) await page.screenshot({ path: `${SHOTS}/live-join-invitation.png` })

await page.locator('input[type=password]').fill('dewis-own-long-password')
await page.locator('[data-testid=join-invitation] button[type=submit]').click()
await page.waitForFunction(() => {
  const t = document.querySelector('[data-testid=workspace-context]')?.textContent ?? ''
  return t.includes('acme') && t.includes('finance')
}, null, { timeout: 20000 })
ok('accepting signs in and opens acme / finance', true)
ok('as an editor', (await page.locator('[data-testid=workspace-context]').innerText()).includes('Editor'))
await page.locator('button[data-testid=org-trigger]').waitFor({ timeout: 10000 })
await page.click('[data-testid=org-trigger]')
await page.locator('[data-testid=org-item]').first().waitFor({ timeout: 5000 })
const orgs = await page.locator('[data-testid=org-item]').allInnerTexts()
ok(`the organization menu lists both (${orgs.length})`,
  orgs.length === 2 && orgs.some((t) => t.includes('globex')) && orgs.some((t) => t.includes('acme')))
if (SHOTS) await page.screenshot({ path: `${SHOTS}/live-join-joined.png` })

await browser.close()
console.log(fails ? `\n${fails} failed` : '\nall passed')
process.exit(fails ? 1 : 0)
