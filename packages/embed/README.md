# @cronos/embed

A report in someone else's application. One script tag, one element, **39.0 KB
gzipped** against a 48 KB budget.

```html
<script type="module" src="https://reports.acme.com/v1/embed/cronos-embed.js"></script>

<cronos-report
  endpoint="https://reports.acme.com"
  token="v1.eyJhdWQiOiJlbWJlZCIsIm9yZyI6ImFjbWUiLCJwcmoiOiJm…"
  report="monthly-invoice-statement"></cronos-report>
```

```bash
bun install
bun run size     # build and check the budget
bun run embed    # drive it in a real browser against a stub API
bun run check    # typecheck + lint + build + budget
```

`bun run embed` drives Chrome. `BROWSER=webkit` and `BROWSER=firefox` run every
check in Safari's engine and in Firefox's — CI runs all three, because this is
the artifact that lives in somebody else's page, in whichever browser their
customer has. Two fingers on a phone are driven in Chrome alone: the other
engines' drivers have no second finger to put down.

## Loaded from the server it talks to

`cronosd` serves this element at `/v1/embed/cronos-embed.js` (compiled into the
binary by `scripts/embed-bundle.sh`), so any frontend loads it from the same
cronos it calls: plain HTML, Vue, Svelte, Angular, and React through
`@cronos/react`. Nothing to install, and the element always matches the
server's API, because it ships with it. From npm or a CDN the two drift, and an
upgraded server meets an old element as an empty panel.

What the host page needs:

- **Its origin in `CRONOS_ORIGINS`.** A module script is fetched in CORS mode,
  so the script is answered through the same allow-list as the API. A page that
  may not call cronos may not load the element either.
- **The cronos origin in its CSP**: `script-src` to load the element and
  `connect-src` for the API.
- **A cronosd that was built with it.** Startup logs `embed-script=true`;
  `false` means a `go build` without the bundle, and the script is a 404. Every
  release archive and image is built with it.

The response is revalidated on every load (`no-cache` with an ETag, so an
unchanged element costs a 304), gzipped when the browser asks, and sent with
`nosniff`. It needs no token: it is code, the same for everybody, and what it
can read is decided by the token the host gives it.

Subresource integrity (`integrity="sha384-…"`) works, and pins the element to
one build: the page breaks on the next cronos upgrade until the hash is
updated. Worth it where cronos is run by someone other than the host; not
where it is your own server.

## What it is not

No builder, no React, no service worker. `apps/portal` is for the people who
write reports; this is for our customers' end users, who did not ask for a
reporting product and should not pay for one in page weight.

That budget makes most of the decisions here, so they are worth stating rather
than rediscovering.

## Getting a token, and what you must not do with it

Your **server** signs it, with `CRONOS_EMBED_KEY`. The browser receives a
string it cannot read or change. Your backend never calls cronos to do it —
the token is a JSON payload and one HMAC, thirty lines in any language
(`integrations/token.ts`).

```
your backend   signs a token pinned to one report and one row scope,
     │         with the embed key
     ▼
   browser  ──(Authorization: Bearer …)──>  cronos
```

Three rules, and the first one is the whole of it:

- **The embed key never reaches the browser.** If `CRONOS_EMBED_KEY` is in a
  frontend bundle, nothing else on this page matters — anyone can sign a token
  for any customer's rows.
- **It is the embed key, not the signing key.** `CRONOS_SIGNING_KEY` signs
  portal sessions and is never given to a host: a backend holding it could sign
  itself an administrator. The embed key is refused for that — see "The embed
  key" in docs/deploying.md.
- **`CRONOS_ORIGINS` names your application exactly**, scheme included:
  `https://app.acme.com`. Never `*`. This API reads an `Authorization` header,
  and a wildcard origin beside a credential is the oldest hole in CORS.
- **Keep the lifetime short.** One hour is `cronos-token`'s default and 24
  hours is the ceiling — cronos refuses a longer one whoever signed it. A token
  minted by a host carries no id, so there is nothing to revoke — expiry is the
  only way one stops working, which is why the number matters.

The token travels in a header and there is no way to pass it in a URL. That is
deliberate: URLs leak through `Referer`, browser history, and every server and
CDN log between you and here. If you find yourself wanting a link rather than a
component, use a **share link** — it is a different feature, it is revocable,
and it refuses the shape that leaks. See `docs/tenancy.md`.

### What a stolen token is worth

Less than it looks, and this is the property to design around. Anyone with
devtools on your page can copy the token and replay it until it expires — that
is true of every bearer credential and cronos does not pretend otherwise. But
the token pins **one report and one row scope**, so what it opens is exactly
what that user was already looking at. There is no request they can construct
with it that widens either.

An XSS in your application is therefore a token theft with the same small blast
radius, rather than a way into somebody else's tenant.

## The token is opaque

This component never decodes the token, never reads a claim from it, and never
decides what anyone may see. It carries it.

Every constraint the token pins is enforced where the query is compiled — the
one place that cannot be edited by whoever opened devtools on the host page.
Filters are therefore *sent as a request*, not applied as a fact. A filter for
a customer the token did not grant returns that caller's own rows or an error;
widening is not something the client can express.

## Values arrive formatted

Every displayable value is a string the server already formatted. Formatting
money in the browser would ship locale rules and currency data to every one of
an ISV's end users, and it would let the number in an embedded tile disagree
with the number in the PDF of the same report. The engine that knew the
currency formats it once, for both. `internal/adapter/render/paginated` makes
the same trade for the same reason.

The one exception is a bar's magnitude, which is a number because the chart has
to compare them. Its label carries the formatted text.

## No `innerHTML`, anywhere

Nodes are built and `textContent` is set. A customer name is data from *our
customer's* database — which is to say, from whoever signed up — so it is
exactly the text an attacker controls in a multi-tenant product. Building nodes
means there is no escaping to get right, rather than escaping that is currently
right. `embed-check.mjs` renders an `onerror` payload as a customer name and
asserts it stayed text.

## Shadow DOM, and no iframe anywhere

There is no iframe path, and there will not be one. An iframe is third-party
HTML in a browsing context — a program, not a document — and it brings
clickjacking, top-level navigation escapes without a strict `sandbox`, storage
partitioning that quietly breaks auth, and `postMessage` as a surface to get
wrong. It also cannot size itself to its content, cannot inherit a host's
theme, and makes every report a scrollbar inside a page.

A shadow root gives the style isolation with none of that: the host's
`.panel { display: none }` cannot reach in, and nothing here leaks out. The
browser check loads the component into a host page that sets exactly that and
asserts we survive it.

## Framework support

The element is the API. It is a standard custom element, so it works wherever
custom elements do:

| Host | What is needed | Checked by |
| :--- | :--- | :--- |
| **React** | `@cronos/react` — a wrapper for properties, custom events and types | `packages/react`, in a real client SPA; `integrations/react` against a real server |
| **Vue 3** | Nothing. Add `isCustomElement` if you use templates rather than `h()` | `bun run vue` |
| **Angular** | `CUSTOM_ELEMENTS_SCHEMA` on the module | — |
| **Svelte** | Nothing | — |
| **Plain HTML** | Nothing | `bun run embed`; `integrations/plain` against a real server |

React is the one that needs a wrapper, and only for three things: `filters` is
a property rather than an attribute, custom events have no React equivalent in
any version, and JSX needs to be told the tag exists. Vue's runtime already
sets a property when the element has one — `vue-check.mjs` asserts it arrives
structured rather than as `[object Object]`, because that is the difference
between "should work" and "does work".

## Theming

CSS custom properties, which are the one thing that *does* cross a shadow
boundary. Set them on the element or anywhere above it.

```css
cronos-report {
  --cr-accent: #0b7285;
  --cr-surface: #fbfbf9;
  --cr-radius: 4px;
  --cr-font: 'Inter', sans-serif;
}
```

There is no `theme` attribute with a list of our opinions. Dark mode follows
`prefers-color-scheme` unless the host overrides the tokens — or names the
theme itself with `data-theme="dark"` or `data-theme="light"` on the element,
for a page with a theme switch of its own.

Structural parts are exposed for the cases custom properties cannot reach:
`::part(panel)`, `::part(stat)`, `::part(table)`, `::part(bar)`,
`::part(point)`, `::part(target)`, `::part(grid)`, `::part(message)`,
`::part(unaffected)`.

## Blocks say when a filter misses them

`docs/report-format.md` promises that a block whose dataset has no binding for a
filter says so, rather than leaving it to be discovered. The server computes
that — it is the only thing that can — and sends a `coverage` per block; this
renders "Not affected by Status" on it.

A filter that quietly applies to some blocks and not others is worse than one
that admits it: someone reading a filtered screen cannot tell which numbers
moved, and will trust the ones that did not.

## API

| | |
| :--- | :--- |
| `endpoint` | attribute — cronos base URL |
| `token` | attribute — signed embed token, opaque |
| `report` | attribute — report name |
| `live` | attribute — `off` stops the report updating itself while open |
| `filters` | **property** — `{ status: { op: 'in', values: ['overdue'] } }`; assigning reloads |
| `cronos:load` | event — a render completed |
| `cronos:error` | event — `detail.message` is safe to show a person |
| `cronos:filter` | event — a reader set a filter from inside the report; `detail` is `{ name, value, filters }`, and `value` is `null` when they let it go |

A map sets filters too — a click on a region sets the filter bound to the
field the map labels its places by, and "Filter to this view" sets an area
filter bound to its coordinates. The element applies them and reloads, as it
would for any change; `cronos:filter` tells a host that keeps the filters
itself, so its copy does not fall behind.

Filters are a property rather than an attribute because they are structured,
and serialising them through an attribute would invite a host page to build
that string themselves.

Left open, a report updates itself on the interval its definition gives
(`live`, 30 seconds unless set): it asks with a tag of what it shows, is told
"unchanged" in an empty answer while nothing is, and redraws only when the
figures moved. It does not blank to "Loading…" between checks, keeps the last
figures through a failed one, and does not ask while the page is hidden.
`cronos:load` fires on each redraw.

One request is in flight at a time; a superseded one is aborted. Filters change
faster than a report loads, and a slow earlier response landing after a fast
later one shows the wrong numbers with nothing on screen saying so.
