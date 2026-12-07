/*
 * The organisation and project switchers, against a real cronosd where one
 * account belongs to two organisations.
 *
 * Started by scripts/live-switcher.sh, which serves acme/finance and
 * globex/retail with Dewi an editor in the first and a viewer in the second,
 * acme's owner in acme alone, and ops, who administers the deployment.
 */
import { chromium, devices } from 'playwright'

const B = process.env.BASE ?? 'http://localhost:5175'
const SHOTS = process.env.SHOTS
const browser = await chromium.launch({ channel: 'chrome', args: ['--no-sandbox'] })
let fails = 0
const ok = (name, cond) => { console.log(`  ${cond ? 'ok  ' : 'FAIL'} ${name}`); if (!cond) fails++ }
const shot = async (page, name) => {
  if (SHOTS) await page.screenshot({ path: `${SHOTS}/${name}.png` })
}

async function signIn(email, device) {
  const ctx = await browser.newContext(device ?? { viewport: { width: 1440, height: 900 }, deviceScaleFactor: 2 })
  const page = await ctx.newPage()
  await page.goto(B, { waitUntil: 'domcontentloaded' })
  await page.locator('[data-testid=sign-in]').waitFor({ timeout: 20000 })
  await page.fill('input[type=email]', email)
  await page.fill('input[type=password]', 'a-long-enough-password')
  await page.click('[data-testid=submit]')
  await page.locator('[data-testid=workspace-context]').waitFor({ timeout: 20000 })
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

await owner.keyboard.press('Escape')

/* -- Settings, split by scope ---------------------------------------------- */
await owner.click('[data-testid=nav-project] a:has-text("Project settings")')
await owner.locator('h1:has-text("Project settings")').waitFor({ timeout: 10000 })
const tabs = await owner.locator('[role=tab]').allInnerTexts()
ok(`project settings is about the project (${tabs.join(', ')})`,
  tabs.join('|').replace(/\d+/g, '') === 'People|Security|Delivery')
await owner.click('[data-testid=nav-organization] a:has-text("Settings")')
await owner.locator('[data-testid=branding]').waitFor({ timeout: 10000 })
ok('and the logo is under the organisation\'s settings',
  new URL(owner.url()).pathname === '/org/settings' &&
  await owner.locator('h1:has-text("Organization settings")').isVisible())
await shot(owner, 'live-org-settings')

/* -- The organisation's people --------------------------------------------- */
await owner.click('[data-testid=nav-organization] a:has-text("People")')
await owner.locator('[data-testid=org-person]').first().waitFor({ timeout: 10000 })
const rows = await owner.locator('[data-testid=org-person]').allInnerTexts()
ok(`the organisation's people are acme's three accounts (${rows.length})`,
  rows.length === 3 && rows.every((r) => !r.includes('globex.example')))
ok('the owner first, marked as owner', /owner@acme\.example/.test(rows[0]) && /Owner/.test(rows[0]))
ok('with the projects each can enter, and as what',
  rows.some((r) => /dewi@acme\.example/.test(r) && /finance · Editor/.test(r)))
await shot(owner, 'live-org-people')

await owner.click('[data-testid=workspace-trigger]')
await owner.locator('[data-testid=workspace-item]').first().waitFor({ timeout: 5000 })
await owner.waitForTimeout(1000)
ok('an owner of one organisation is not offered Global',
  await owner.locator('[data-testid=platform-link]').count() === 0)

/* -- The platform console --------------------------------------------------- */
const ops = await signIn('ops@acme.example')
await ops.click('[data-testid=workspace-trigger]')
await ops.locator('[data-testid=platform-link]').waitFor({ timeout: 10000 })
ok('a platform administrator is offered Global in the header\'s project menu', true)
await shot(ops, 'live-platform-global-menu')
await ops.click('[data-testid=platform-link]')
await ops.locator('[data-testid=platform-tenants]').waitFor({ timeout: 15000 })
ok('it opens in the same shell as the rest of the portal, with its own sidebar group',
  await ops.locator('[data-testid=sidebar]').isVisible() &&
  await ops.locator('[data-testid=nav-platform]').isVisible() &&
  await ops.locator('[data-testid=nav-project]').count() === 0)
const tenants = await text(ops, '[data-testid=platform-tenants]')
ok('the header says Global, with no organization beside it',
  (await text(ops, '[data-testid=workspace-context]')).includes('Global') &&
  await ops.locator('[data-testid=org-trigger]').count() === 0)
ok('and lists the server\'s organizations', tenants.toLowerCase().includes('acme') && tenants.toLowerCase().includes('globex'))
await shot(ops, 'live-platform-console')
await ops.click('[data-testid=onboard-toggle]')
await ops.fill('[data-testid=onboard-org]', 'initech')
await ops.fill('[data-testid=onboard-project]', 'billing')
await ops.fill('[data-testid=onboard-email]', 'peter@initech.example')
await ops.fill('[data-testid=onboard-password]', 'a-long-enough-password')
await shot(ops, 'live-platform-new-org')
await ops.click('[data-testid=onboard-save]')
await ops.locator('[data-testid=platform-org]:has-text("initech")').waitFor({ timeout: 10000 })
ok('a new organization is created with its first account',
  (await text(ops, '[data-testid=platform-tenants]')).toLowerCase().includes('billing'))
await ops.click('[data-testid=nav-platform] a:has-text("People")')
await ops.locator('[data-testid=platform-people]').waitFor({ timeout: 5000 })
ok('people have their own page in the console',
  new URL(ops.url()).pathname === '/platform/people' &&
  (await ops.locator('[data-testid=platform-person]').count()) === 5)
await ops.fill('[data-testid=platform-search]', 'globex')
ok('and searching finds them by organization',
  (await ops.locator('[data-testid=platform-person]').count()) === 1)
await shot(ops, 'live-platform-people')
await ops.click('[data-testid=nav-platform] a:has-text("Administrators")')
await ops.locator('[data-testid=platform-admins]').waitFor({ timeout: 5000 })
ok('administrators have theirs', (await text(ops, '[data-testid=platform-admins]')).includes('ops@acme.example'))
await shot(ops, 'live-platform-admins')
await ops.click('[data-testid=nav-platform] a:has-text("Updates")')
await ops.locator('[data-testid=updates-release]').waitFor({ timeout: 10000 })
ok('updates have their page in the console too', new URL(ops.url()).pathname === '/platform/updates')
await shot(ops, 'live-platform-updates')
await ops.click('[data-testid=nav-platform] a:has-text("Workers")')
await ops.locator('[data-testid=platform-workers]').waitFor({ timeout: 5000 })
ok('workers have their own page in the console', new URL(ops.url()).pathname === '/platform/workers')
await ops.click('[data-testid=worker-add-toggle]')
await ops.fill('[data-testid=worker-name]', 'aws-jakarta')
await ops.fill('input[placeholder=mulford]', 'globex')
await ops.fill('input[placeholder=main]', 'retail')
await ops.fill('input[placeholder="dashboard.mulford.id"]', 'reports.globex.example')
await ops.click('[data-testid=worker-save]')
await ops.locator('[data-testid=worker-token]').waitFor({ timeout: 10000 })
ok('adding a worker shows its one-time token, and lists it',
  await ops.locator('[data-testid=worker-aws-jakarta]').isVisible())
await shot(ops, 'live-platform-workers')
await ops.click('[data-testid=worker-aws-jakarta] [data-testid=row-menu]')
await ops.click('[data-testid=worker-ask-remove-aws-jakarta]')
const red = await ops.locator('[data-testid=worker-remove-aws-jakarta]')
  .evaluate((b) => getComputedStyle(b).backgroundColor)
ok(`a red button is still red with the static palettes trimmed (${red})`,
  /^rgb\((\d+)/.test(red) && Number(red.match(/^rgb\((\d+), (\d+), (\d+)/)[1]) > 150 &&
  Number(red.match(/^rgb\((\d+), (\d+), (\d+)/)[3]) < 100)
await ops.click('[data-testid=worker-aws-jakarta] button:has-text("Keep")')
ok('with no back link of its own in the sidebar',
  await ops.locator('[data-testid=sidebar] a:has-text("Back")').count() === 0)
await ops.click('[data-testid=workspace-trigger]')
await ops.click('[data-testid=workspace-item]:has-text("finance")')
await ops.locator('[data-testid=nav-project]').waitFor({ timeout: 10000 })
ok('choosing a project in the header leaves the console for its reports', new URL(ops.url()).pathname === '/')

await dewi.goto(B, { waitUntil: 'domcontentloaded' })
await dewi.click('[data-testid=workspace-trigger]')
await dewi.locator('[data-testid=workspace-item]').first().waitFor({ timeout: 5000 })
await dewi.waitForTimeout(1000)
ok('somebody who only uses projects is not offered Global',
  await dewi.locator('[data-testid=platform-link]').count() === 0)
await dewi.keyboard.press('Escape')

/* Somebody else who follows a link to it is told, and shown nothing. */
await dewi.goto(`${B}/platform`, { waitUntil: 'domcontentloaded' })
await dewi.locator('[data-testid=platform-refused]').waitFor({ timeout: 15000 })
ok('anybody else is told it is for platform administrators',
  await dewi.locator('[data-testid=platform-tenants]').count() === 0)

/* The console on a phone: the same drawer as every other page. */
const opsPhone = await signIn('ops@acme.example', devices['iPhone 14'])
await opsPhone.goto(`${B}/platform`, { waitUntil: 'domcontentloaded' })
await opsPhone.locator('[data-testid=platform-tenants]').waitFor({ timeout: 15000 })
ok('on a phone the console fits the screen',
  await opsPhone.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth))
await shot(opsPhone, 'live-platform-phone')
await opsPhone.click('[data-testid=drawer-toggle]')
await opsPhone.locator('[data-testid=nav-platform]').waitFor({ timeout: 5000 })
ok('and its sections are in the drawer',
  (await opsPhone.locator('[data-testid=nav-platform] a').count()) === 5)
await opsPhone.waitForTimeout(400) // the drawer's slide, so the picture is of where it stops
await shot(opsPhone, 'live-platform-phone-drawer')
await opsPhone.click('[data-testid=nav-platform] a:has-text("People")')
await opsPhone.locator('[data-testid=platform-people]').waitFor({ timeout: 5000 })
await shot(opsPhone, 'live-platform-phone-people')
await opsPhone.goto(`${B}/platform/workers`, { waitUntil: 'domcontentloaded' })
await opsPhone.locator('[data-testid=platform-workers]').waitFor({ timeout: 15000 })
await shot(opsPhone, 'live-platform-phone-workers')

/* -- On a phone ------------------------------------------------------------ */
const phone = await signIn('owner@acme.example', devices['iPhone 14'])
await phone.locator('[data-testid=workspace-trigger]').waitFor({ timeout: 10000 })
ok('on a phone the header still names the project',
  (await phone.locator('[data-testid=workspace-trigger]').innerText()).includes('finance'))
await phone.click('[data-testid=workspace-trigger]')
await phone.locator('[data-testid=workspace-item]').first().waitFor({ timeout: 5000 })
const menu = await phone.locator('[data-testid=workspace-menu]').boundingBox()
ok('and its project menu fits the screen', menu.x >= 0 && menu.x + menu.width <= 390)
await shot(phone, 'live-phone-project-menu')
await phone.keyboard.press('Escape')
await phone.click('[data-testid=drawer-toggle]')
await phone.locator('[data-testid=nav-organization]').waitFor({ timeout: 5000 })
ok('the drawer holds both groups',
  await phone.locator('[data-testid=nav-project]').isVisible() &&
  await phone.locator('[data-testid=nav-organization]').isVisible())
await shot(phone, 'live-phone-drawer')

await browser.close()
console.log(fails ? `\n${fails} failed` : '\nall passed')
process.exit(fails ? 1 : 0)
