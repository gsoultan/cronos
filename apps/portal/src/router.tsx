import { createRootRoute, createRoute, createRouter, lazyRouteComponent } from '@tanstack/react-router'
import { Shell } from './components/Shell'

const rootRoute = createRootRoute({ component: Shell })

/* The list is the landing route. It used to ship in the first bundle, and
   React 19.3 grew that bundle past its budget; the list's Mantine controls were
   the 22 KB that could move. Its chunk is asked for the moment this module
   runs, so it arrives alongside the catalogue it lists rather than after it —
   the list cannot draw before that answer anyway. Everything else loads on
   navigation: charts, the virtualiser and the filter builder are the bulk of
   the app and no one needs them to read a list of report names. */
const reportsPage = () => import('./routes/ReportsPage')
void reportsPage()
const indexRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/',
  component: lazyRouteComponent(reportsPage, 'ReportsPage'),
})

const reportRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/reports/$name',
  component: lazyRouteComponent(() => import('./routes/ReportPage'), 'ReportPage'),
})

const newReportRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/reports/new',
  component: lazyRouteComponent(() => import('./routes/NewReportPage'), 'NewReportPage'),
})

/* One loader for both pages the account menu opens, for the reason editPages
   gives below: each import() writes its chunk's dependency list into the first
   screen's bundle, and that bundle is at its budget. */
const accountPages = () => import('./routes/AccountPage')

const accountRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/account',
  component: lazyRouteComponent(accountPages, 'AccountPage'),
})

/* What cronos is, which build is answering, and whose it is. Opened from the
   account menu, so it loads with the account's own page. */
const aboutRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/about',
  component: lazyRouteComponent(accountPages, 'AboutPage'),
})

const settingsRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/settings',
  component: lazyRouteComponent(() => import('./routes/SettingsPage'), 'SettingsPage'),
})

const dataRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/data',
  component: lazyRouteComponent(() => import('./routes/DataPage'), 'DataPage'),
})

/* Outside the shell, and outside sign-in. A share is read by somebody with no
   account, which is the whole point of handing one out. */
const sharedRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/s/$id',
  component: lazyRouteComponent(() => import('./routes/SharedPage'), 'SharedPage'),
})

/* Setting a password from an invitation. Reached by somebody with no account,
   so it sits beside the shared-report route on the near side of the sign-in
   check. */
const passwordPages = () => import('./routes/PasswordPages')

const invitationRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/invitation',
  component: lazyRouteComponent(passwordPages, 'InvitationPage'),
})

/* Setting a new password from a link. Beside the invitation route and on the
   same side of the sign-in check, because the person opening it cannot sign in
   — which is the whole reason they were sent it. */
const resetRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/reset',
  component: lazyRouteComponent(passwordPages, 'ResetPage'),
})

const activityRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/activity',
  component: lazyRouteComponent(() => import('./routes/ActivityPage'), 'ActivityPage'),
})

/** A search value that is a non-empty string, or nothing. */
function text(v: unknown): string | undefined {
  return typeof v === 'string' && v ? v : undefined
}

/* The organization's, not a project's: a database several projects read is
   one place to fix, so the page lives above them. `project` narrows it and
   `fix` opens one recommendation, so either can be linked to. */
export const performanceRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/org/performance',
  validateSearch: (s: Record<string, unknown>) => ({ project: text(s.project), fix: text(s.fix) }),
  component: lazyRouteComponent(() => import('./routes/PerformancePage'), 'PerformancePage'),
})

/* Editing is its own route rather than a panel, so a definition somebody is
   part-way through changing has a URL — which is what makes it linkable, and
   what makes the browser's back button mean "leave the editor". */
/* One loader for every editor: each import() carries its chunk's dependency
   list into this, the first screen's bundle, and four copies of the same
   list were the price of writing the import out at each route. */
const editPages = () => import('./routes/EditPages')

const editReportRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/reports/$name/edit',
  component: lazyRouteComponent(editPages, 'EditReportPage'),
})

const editDatasetRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/data/datasets/$name/edit',
  component: lazyRouteComponent(editPages, 'EditDatasetPage'),
})

const editSourceRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/data/sources/$name/edit',
  component: lazyRouteComponent(editPages, 'EditDataSourcePage'),
})

const moveSourceRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/data/sources/$name/move',
  component: lazyRouteComponent(editPages, 'MoveSourcePage'),
})

const editScheduleRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/schedules/$name/edit',
  component: lazyRouteComponent(editPages, 'EditSchedulePage'),
})

/* One organisation's projects: where the organisation switcher lands, since
   switching organisation means choosing a project in it. The organisation is
   in the query so the page is linkable and says which one it is about. */
const orgProjectsRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/org/projects',
  validateSearch: (s: Record<string, unknown>): { org?: string } =>
    typeof s.org === 'string' && s.org ? { org: s.org } : {},
  component: lazyRouteComponent(() => import('./routes/OrgProjectsPage'), 'OrgProjectsPage'),
})

/* Everybody in the organisation, across its projects. */
const orgPeopleRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/org/people',
  component: lazyRouteComponent(() => import('./routes/OrgPeoplePage'), 'OrgPeoplePage'),
})

/* The organisation's own settings: its name and its logo, apart from any
   project's. */
const orgSettingsRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/org/settings',
  component: lazyRouteComponent(() => import('./routes/OrgSettingsPage'), 'OrgSettingsPage'),
})

/* The platform console: the server rather than one organization, in the same
   shell as everything else. One route and one chunk for all of it, because
   none of it belongs on anybody's first screen; the console chooses its page
   from the rest of the path (routes/platform/PlatformConsole). */
const platformRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/platform/$',
  component: lazyRouteComponent(() => import('./routes/platform/PlatformConsole'), 'PlatformConsole'),
})

const schedulesRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/schedules',
  component: lazyRouteComponent(() => import('./routes/SchedulesPage'), 'SchedulesPage'),
})

const routeTree = rootRoute.addChildren([
  indexRoute, newReportRoute, reportRoute, settingsRoute, accountRoute, aboutRoute,
  dataRoute, schedulesRoute, activityRoute, performanceRoute, sharedRoute, invitationRoute, resetRoute,
  editReportRoute, editDatasetRoute, editSourceRoute, moveSourceRoute, editScheduleRoute,
  orgProjectsRoute, orgPeopleRoute, orgSettingsRoute, platformRoute,
])

/* defaultPreload 'intent' fetches the route chunk on hover, so the split is
   invisible in use — the chunk is usually there before the click lands. */
export const router = createRouter({ routeTree, defaultPreload: 'intent' })

declare module '@tanstack/react-router' {
  interface Register {
    router: typeof router
  }
}
