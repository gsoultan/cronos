/*
 * The organisation and project switchers, against a real cronosd where one
 * account belongs to two organisations.
 *
 * Started by scripts/live-switcher.sh, which serves acme/finance and
 * globex/retail with Dewi an editor in the first and a viewer in the second,
 * and acme's owner in acme alone.
 */
import { chromium } from 'playwright'

const B = process.env.BASE ?? 'http://localhost:5175'
const SHOTS = process.env.SHOTS
const browser = await chromium.launch({ channel: 'chrome', args: ['--no-sandbox'] })
let fails = 0
const ok = (name, cond) => { console.log(`  ${cond ? 'ok  ' : 'FAIL'} ${name}`); if (!cond) fails++ }
const shot = async (page, name) => {
  if (SHOTS) await page.screenshot({ path: `${SHOTS}/${name}.png` })
}

async function signIn(email) {
  const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 }, deviceScaleFactor: 2 })
  const page = await ctx.newPage()
  await page.goto(B, { waitUntil: 'domcontentloaded' })
  await page.locator('[data-testid=sign-in]').waitFor({ timeout: 20000 })
  await page.fill('input[type=email]', email)
  await page.fill('input[type=password]', 'a-long-enough-password')
  await page.click('[data-testid=submit]')
  await page.locator('[data-testid=sidebar]').waitFor({ timeout: 20000 })
  return page
}

const text = async (page, sel) => (await page.locator(sel).innerText()).replace(/\s+/g, ' ')

/* -- Dewi: two organisations -------------------------------------------- */
const dewi = await signIn('dewi@acme.example')
await dewi.locator('button[data-testid=org-trigger]').waitFor({ timeout: 10000 })
ok('with two organisations the organisation is a menu', true)
ok('the header names acme and finance',
  (await text(dewi, '[data-testid=workspace-context]')).includes('acme') &&
  (await text(dewi, '[data-testid=workspace-context]')).includes('finance'))
ok('an editor gets the project pages',
  (await text(dewi, '[data-testid=nav-project]')).includes('Data'))
ok('and a member of the organisation no organisation section',
  await dewi.locator('[data-testid=nav-organization]').count() === 0)

await dewi.click('[data-testid=org-trigger]')
await dewi.locator('[data-testid=org-item]').first().waitFor({ timeout: 5000 })
const orgs = await dewi.locator('[data-testid=org-item]').allInnerTexts()
ok(`the menu lists both organisations (${orgs.length})`,
  orgs.length === 2 && orgs.some((t) => t.includes('globex')))
ok('with the role and the project count', orgs.some((t) => /Member · 1 project/.test(t)))
await shot(dewi, 'live-org-menu')

await dewi.click('[data-testid=org-item]:has-text("globex")')
await dewi.locator('[data-testid=org-project]').first().waitFor({ timeout: 10000 })
ok('picking globex opens its project list, and opens no project',
  new URL(dewi.url()).pathname === '/org/projects' &&
  (await text(dewi, '[data-testid=workspace-context]')).includes('finance'))
ok('the list is the one project she is in there',
  (await dewi.locator('[data-testid=org-project]').count()) === 1 &&
  (await text(dewi, '[data-testid=org-projects]')).includes('retail'))
await shot(dewi, 'live-org-projects')

await dewi.click('[data-testid=org-project]:has-text("retail")')
await dewi.waitForFunction(() =>
  document.querySelector('[data-testid=workspace-context]')?.textContent?.includes('retail'),
  null, { timeout: 15000 })
const ctx = await text(dewi, '[data-testid=workspace-context]')
ok('opening it moves the session to globex / retail', ctx.includes('globex') && ctx.includes('retail'))
ok('where she is a viewer', ctx.includes('Viewer'))
await dewi.waitForTimeout(800)
const body = await dewi.locator('main').innerText()
ok('and reads globex reports', /deliveries/i.test(body))
ok('and none of acme', !/customer.overview/i.test(body))
ok('a viewer is offered the reports and nothing else',
  (await dewi.locator('[data-testid=nav-project] a').count()) === 1)
await shot(dewi, 'live-globex-viewer')

/* -- The owner: one organisation ------------------------------------------ */
const owner = await signIn('owner@acme.example')
await owner.locator('[data-testid=org-trigger]').waitFor({ timeout: 10000 })
await owner.waitForTimeout(800)
ok('with one organisation it is a label, not a menu',
  await owner.locator('button[data-testid=org-trigger]').count() === 0)
ok('an owner gets the organisation section',
  (await text(owner, '[data-testid=nav-organization]')).includes('Projects'))
await owner.click('[data-testid=workspace-trigger]')
await owner.locator('[data-testid=workspace-item]').first().waitFor({ timeout: 5000 })
await shot(owner, 'live-owner-projects-menu')
const listed = await owner.locator('[data-testid=workspace-item]').allInnerTexts()
ok('the project menu lists acme projects only', listed.every((t) => !t.includes('retail')))

await browser.close()
console.log(fails ? `\n${fails} failed` : '\nall passed')
process.exit(fails ? 1 : 0)
