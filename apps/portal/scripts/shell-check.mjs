/*
 * The app shell: header, sidebar collapse, persistence, focus mode.
 * Editor-specific behaviour lives in builder-check.mjs.
 */
import { chromium } from 'playwright'
import { until, settle } from './until.mjs'

const B = process.env.BASE ?? 'http://localhost:5173'
const browser = await chromium.launch({ channel: 'chrome', args: ['--no-sandbox'] })
const page = await (await browser.newContext({ viewport: { width: 1600, height: 1000 } })).newPage()

let fails = 0
const ok = (name, cond) => { console.log(`  ${cond ? 'ok  ' : 'FAIL'} ${name}`); if (!cond) fails++ }
const collapsed = () => page.getAttribute('[data-testid=sidebar]', 'data-collapsed')
const mainWidth = async () => (await page.locator('#main').boundingBox()).width

await page.goto(`${B}/data`, { waitUntil: 'domcontentloaded' })
await page.waitForSelector('[data-testid=sidebar]')
ok('sidebar starts expanded', await collapsed() === 'false')
ok('header renders the breadcrumb', await page.locator('nav[aria-label=Breadcrumb]').isVisible())

const wide = await mainWidth()
await page.click('[data-testid=sidebar-toggle]')
ok('toggle collapses the sidebar', await until(collapsed, 'true'))
const narrow = await mainWidth()
ok(`content grows when collapsed (${Math.round(wide)} → ${Math.round(narrow)})`, narrow > wide)
ok('collapsed rail still shows the workspace trigger',
  await page.locator('[data-testid=workspace-trigger]').isVisible())

await page.keyboard.press('[')
ok('"[" expands again', await until(collapsed, 'false'))

// The shortcut must not fire while typing.
await page.keyboard.press('ControlOrMeta+k')
await page.locator('[data-testid=jump-input]').fill('a[b')
await settle()
ok('"[" typed into a field does not toggle', await collapsed() === 'false')
ok('the bracket reached the input',
  (await page.locator('[data-testid=jump-input]').inputValue()).includes('['))
await page.keyboard.press('Escape')
ok('Escape closes ⌘K', await until(() => page.locator('[data-testid=jump-to]').count(), 0))

// ⌘K goes somewhere: the header search used to keep what was typed and do nothing.
await page.click('[data-testid=jump-button]')
await page.locator('[data-testid=jump-input]').fill('sched')
await page.keyboard.press('Enter')
ok('⌘K takes you to what you typed',
  await until(() => new URL(page.url()).pathname, '/schedules'))
await page.goto(`${B}/data`, { waitUntil: 'domcontentloaded' })
await page.waitForSelector('[data-testid=sidebar]')

// Account, theme and sign-out live behind the avatar.
await page.click('[data-testid=account-menu]')
// The panel loads on first open, so it is waited for rather than read at once.
await page.locator('[role=menu][aria-label="Your account"]').waitFor({ timeout: 5000 })
ok('the avatar opens a menu with the theme in it',
  await page.getByRole('menuitem', { name: /dark theme/i }).isVisible())
await page.keyboard.press('Escape')
ok('Escape closes it', await until(() => page.getByRole('menu').count(), 0))

// Collapse persists across a reload.
await page.click('[data-testid=sidebar-toggle]')
await until(collapsed, 'true')
await page.reload({ waitUntil: 'domcontentloaded' })
ok('collapse survives a reload', await until(collapsed, 'true'))

// Focus mode: the editor collapses the rail without writing the preference.
await page.click('[data-testid=sidebar-toggle]')
ok('expanded again before entering the editor', await until(collapsed, 'false'))
await page.goto(`${B}/reports/new`, { waitUntil: 'domcontentloaded' })
ok('the editor collapses the rail', await until(collapsed, 'true'))
await page.goto(`${B}/data`, { waitUntil: 'domcontentloaded' })
ok('leaving the editor restores the preference', await until(collapsed, 'false'))

// The platform console is the deployment, not a tenant: its own frame, with no
// organisation or project switcher to mistake it for one of theirs.
await page.goto(`${B}/platform`, { waitUntil: 'domcontentloaded' })
await page.waitForSelector('[data-testid=platform-shell]')
ok('the platform console has its own frame',
  await page.locator('[data-testid=org-trigger]').count() === 0 &&
  await page.locator('[data-testid=sidebar]').count() === 0)
ok('with its own entries',
  (await page.locator('[data-testid=platform-nav]').allInnerTexts()).join('|') === 'Organizations|Workers|Updates')
await page.click('[data-testid=platform-nav]:has-text("Workers")')
ok('the workers page has its place', await page.locator('[data-testid=workers-page]').isVisible())
await page.click('[data-testid=platform-nav]:has-text("Updates")')
ok('the updates page has its place', await page.locator('[data-testid=updates-page]').isVisible())
await page.click('[data-testid=platform-back]')
await page.waitForSelector('[data-testid=org-trigger]')
ok('and one link back to the project', new URL(page.url()).pathname === '/')

console.log(fails ? `\n${fails} failed` : '\nall passed')
await browser.close()
process.exit(fails ? 1 : 0)
