/*
 * The two pages that set a password from a link: accepting an invitation and
 * resetting a forgotten one.
 *
 * One module so the router needs one loader for both (see passwordPages in
 * router.tsx). They share every dependency already, so neither grows: what
 * goes is a second import() and its dependency list in the first screen's
 * bundle, which is at its budget.
 */
export { InvitationPage } from './InvitationPage'
export { ResetPage } from './ResetPage'
