# @cronos/react

A cronos report in a React application. **1.4 KB gzipped** — React is not
included, and neither is the report element: it is loaded at run time from the
cronos server you pass as `endpoint`, so it is always the build that matches
that server's API.

## Quick start

**1. Install.**

```bash
bun add @cronos/react     # or npm install @cronos/react
```

**2. Add a token route to your backend.** Your server knows who is signed in,
decides which rows they may read, and signs a short-lived token with
`CRONOS_EMBED_KEY`. That key never goes to the browser.
[`integrations/token.ts`](../../integrations/token.ts) is the whole signing
function, about thirty lines, and you can port it to any language.

```
POST /api/report-token   →   { "token": "v1.…", "expiresAt": 1765012345 }
```

**3. Show the report.** The component asks your route for a token, and asks
again before each one expires.

```tsx
import { CronosReport } from '@cronos/react'

export function Billing() {
  return (
    <CronosReport
      endpoint="https://reports.acme.com"
      report="billing-summary"
      tokenProvider={() => fetch('/api/report-token', { method: 'POST' }).then((r) => r.json())}
    />
  )
}
```

**4. Allow your site's origin** in `CRONOS_ORIGINS` on the cronos server.

You're done. Everything else is optional:

| You want to | Use |
| :--- | :--- |
| Filter the report from your own controls | `filters={{ status: { op: 'in', values: ['overdue'] } }}` (an inline object is fine) |
| Hear when a reader clicks a chart to filter | `onFilter={(e) => …}`, where `e.filters` is everything set now |
| Show your own message on failure | `onError={(e) => toast(e.message)}` |
| Switch users | `key={user.id}`, so the next user's token never meets the last one's report |
| Manage the token yourself | `token={token}` in place of `tokenProvider`, and replace it before it expires |
| Use the token logic elsewhere | `useEmbedToken(provider, key)` returns `{ token, error }` |

`expiresAt` may be in seconds or milliseconds since 1970, or ISO 8601. If the
token route fails before the first token arrives, `onError` hears why. If it
fails later, the component retries quietly every 30 seconds while the current
token still works.

```bash
bun run size     # build and check the budget
bun run react    # drive it in a real client-side React app
bun run check    # typecheck + lint + build + budget
```

## Where the element comes from

`endpoint` + `/v1/embed/cronos-embed.js`, imported once per page the first
time a `<CronosReport>` mounts. Nothing renders until it is defined, and a
failure — a cronosd that refused your origin, or one built without the element
— reaches `onError` rather than leaving an empty box. The cause is logged to
the console for whoever is debugging.

Because of that, **`endpoint` decides what code runs on your page**, not only
where its data comes from:

- It must be an absolute `https://` URL (`http://` for local development).
  `data:`, `blob:` and relative URLs are refused.
- It must be a **constant in your code or build config**, never read from a
  query string, local storage or anything else a visitor can set.
- Your CSP should name it in `script-src` and `connect-src`, which is the
  control that holds even if the rule above is broken somewhere.
- Your application's origin must be in `CRONOS_ORIGINS`: the element is a
  module script, fetched in CORS mode.

## Where the token comes from

From your own backend, over a route your application already authenticates.
Never from the browser, and never from a signing key in a bundle.
`integrations/server.ts` is that route, runnable, and `integrations/react` is
this component using it through `tokenProvider`.

The scope is decided **on your server, per user**. Passing a scope from the
browser would mean the browser choosing whose rows it sees, which is the whole
thing this design exists to prevent — `filters` narrows what a token already
allows and can never widen it.

Set `CRONOS_ORIGINS` to your application's exact origin, scheme included, and
never `*`. The full account is in `@cronos/embed`'s README under *Getting a
token*; everything there applies here, because this is the same element.

## Why a wrapper exists at all

The thing underneath is a standard custom element, and in Vue or Svelte you
would load it from the server with one script tag and use it directly. React needs three things it does not do
for custom elements:

1. **`filters` is a property, not an attribute.** React 18 stringifies object
   props to `"[object Object]"`. React 19 assigns properties, but only ones it
   can see on the instance when it renders.
2. **Custom events have no React equivalent.** `cronos:load` is not
   `onCronosLoad` in any React version, so listeners are bound by hand.
3. **JSX has to be told the tag exists**, or `<cronos-report>` is a type error
   and the usual fix is casting it to `any` — which throws away the checking
   this package is for.

That is the whole package. It is a thin wrapper by intent, not by accident: the
element is the API, and anything clever here would be a second API to keep in
step with it.

## An inline `filters` object is safe

```tsx
filters={{ status: { op: 'eq', values: ['overdue'] } }}
```

That is a new object on every render. Keyed on identity it would reload
forever — and each reload sets state, which renders, which builds another
object. It looks like a working demo until someone opens the network tab.

Filters are compared **by value**, both here and in the element, so this
refetches when the value changed and not when the parent re-rendered. Call
`ref.current.load()` to force a refresh.

`react-check.mjs` asserts this against a real reconciler: two parent
re-renders, zero requests.

## Client-side React is the target

There is no `'use client'` directive and no hydration machinery. Your app is a
React SPA — Vite, CRA, your own router — and adding server-component ceremony
for a case nobody has would only make this harder to read.

The bundle *is* importable on a server, so a Next.js route that imports it does
not 500. That is one guard, not a design.

## StrictMode

React's development double-mount does not double-fetch. A component that
fetches on mount without cleaning up would, and an ISV developing against us
would see doubled API usage and reasonably blame the widget.

## API

| Prop | |
| :--- | :--- |
| `endpoint` | cronos base URL |
| `token` | signed embed token, minted by your server; opaque to the browser |
| `report` | report name |
| `filters` | `{ status: { op: 'in', values: ['overdue'] } }` — compared by value |
| `onLoad` | `({ report }) => void` |
| `onError` | `({ message }) => void` — the message is safe to show a person |
| `onFilter` | `({ name, value, filters }) => void` — a reader set a filter from inside the report |
| `className`, `style` | applied to the host element |

A map can set the report's filters: a click on a region, or "Filter to this
view". The element applies them itself. A host that holds `filters` in state
should take them from `onFilter` — `onFilter={(e) => setFilters(e.filters)}` —
or its next change of `filters` puts back the ones the reader replaced.

Theming is CSS custom properties on the element — see
[`@cronos/embed`](../embed/README.md). React props are for behaviour; CSS is
for appearance, and a `theme` prop would be a worse version of a stylesheet.
