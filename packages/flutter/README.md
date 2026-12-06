# cronos_flutter

Cronos reports in a Flutter app. You get one widget, and it uses the same embed
tokens as the web element, so your backend doesn't change.

```dart
CronosReport(
  endpoint: Uri.parse('https://reports.acme.com'),
  report: 'billing-summary',
  tokenProvider: () => api.reportToken(),
  renderer: CronosRenderer.auto, // the default; or .native, .web
)
```

The widget gets a new token before the old one runs out, and it shows loading
and error states in your app's theme.

## Native, web or auto

You choose how each report is drawn with `renderer:`. Your backend and your
token code are the same either way.

| | `CronosRenderer.native` | `CronosRenderer.web` | `CronosRenderer.auto` (default) |
| :--- | :--- | :--- | :--- |
| Drawn by | Flutter | The web element in a WebView | Native when it can, web otherwise |
| Looks like | Your app: its theme, fonts and dark mode | The web report, exactly | Either |
| Draws | Stat tiles, text, tables, and bar, column, line, area, pie and donut charts | Every block, maps included | Every block |
| A chart it can't draw | Shows a notice in its place | — | Opens the report on the web instead |
| Tap a chart | Filter to it, or show its rows, in a bottom sheet | The same, in the web element | Either |
| Filters | Chips, plus a filter sheet | The web filter bar | Either |
| Needs | Nothing extra | `webview_flutter` (Android, iOS, macOS) | Both |

Pick **auto** unless you have a reason not to. Use **native** when a report is
built from the chart types above and you want it to look like the rest of your
app. Use **web** for maps and the more specialised charts (waterfall, sankey,
timeline and so on), or when it has to match the web exactly.

Native mode is strict about what it draws. A chart with something it doesn't
draw yet, such as a forecast, a reference line or values below zero, counts as
one it can't draw, so `auto` never shows a chart with a piece missing. To see
which renderer `auto` picked, pass `onRenderer: (r) => …`.

## Integrate it in four steps

### 1. Add the package

The package isn't on pub.dev yet. Depend on it from the repository:

```yaml
dependencies:
  cronos_flutter:
    git:
      url: https://github.com/gsoultan/cronos
      path: packages/flutter
```

Supported platforms are Android, iOS and macOS, through
[webview_flutter](https://pub.dev/packages/webview_flutter). On Android the app
needs `<uses-permission android:name="android.permission.INTERNET"/>`. Allow
cleartext HTTP only for a local cronos during development.

### 2. Sign tokens on your backend

This step is the same as for a web page. Your server knows who is signed in,
decides which rows they may read, and signs a token with `CRONOS_EMBED_KEY`.
The app never holds that key.

```
POST /api/report-token   →   { "token": "v1.…", "expiresAt": 1765012345 }
```

[`integrations/token.ts`](../../integrations/token.ts) is the whole signing
function, about thirty lines, and you can port it to any language.
[`integrations/server.ts`](../../integrations/server.ts) shows the route around
it. `expiresAt` may be in seconds, milliseconds or ISO 8601.

### 3. Fetch the token in the app

```dart
Future<CronosToken> reportToken() async {
  final res = await myApi.post('/api/report-token'); // your app's own auth
  return CronosToken.fromJson(res.json);
}
```

The widget calls this once to open the report, and again shortly before each
token expires.

### 4. Show the report

```dart
CronosReport(
  endpoint: Uri.parse('https://reports.acme.com'),
  report: 'billing-summary',
  tokenProvider: reportToken,
)
```

**You don't need a CORS entry.** The report loads from cronos's own
`/v1/embed/frame` page, so `CRONOS_ORIGINS` doesn't need to list your app.

## Doing more

| You want to | Use |
| :--- | :--- |
| Open the report already filtered | `filters: {'region': CronosFilter('in', ['Europe'])}` |
| Drive filters from your own controls | `showFilterBar: false` and a `CronosController`, then `controller.setFilters({...})` |
| Know when a reader clicks a chart to filter | `onFilter: (e) => …`, where `e.name`, `e.value` and `e.filters` are what is set now |
| Match your brand's chart colours (native) | `palette: CronosPalette(series: [...])` |
| Reload, for example on pull-to-refresh | `controller.reload()` (it fetches a fresh token too) |
| React to a failure | `onError: (e) => …`, where `e.fromServer` is false when your token provider failed |
| Use your own loading or error screen | `loadingBuilder:` and `errorBuilder: (context, error, retry) => …` |
| Open links from inside a report (map credits) | `onOpenLink: (uri) => launchUrl(uri)` |

In native mode the report has pull-to-refresh built in when it fills a
bounded height.

**Sizing.** If you give the widget a bounded height (inside `Expanded`, or a
`SizedBox`), it fills that height and scrolls inside. In a `ListView` or other
unbounded parent, it grows to the report's own height.

## How it works

**Native.** The widget asks cronos for the report's data with the token
(`POST /v1/embed/reports/{name}`, the same route the web element uses) and
draws it with Flutter. Rows behind a mark come from `…/rows`. A native app
sends no Origin header, so no CORS entry is involved.

**Web.**

```
  your app                         your backend                cronos
  CronosReport ── tokenProvider ──> POST /api/report-token
               <── {token, expiresAt}  (signed with CRONOS_EMBED_KEY)
  WebView ─────────── GET /v1/embed/frame ─────────────────────> page + element
          ── cronosFrame.open({report, token}) via JS bridge
          ── POST /v1/embed/reports/billing-summary  (same origin) ──>
          <── CronosHost: ready · load · error · filter · height
```

- The token passes through the WebView's JavaScript bridge as JSON data. It is
  never in a URL, where it could end up in logs or history.
- The WebView only goes to the frame page. Any other link goes to `onOpenLink`
  and never replaces the report.
- The frame page refuses to be framed by a web page, so it is never an iframe
  route into cronos.

## Example app

[`example/`](example) shows a report against the example backend in
`integrations/`. Run the backend as `integrations/README.md` describes, then:

```bash
cd packages/flutter/example
flutter create --platforms=android,ios .   # once, to add the platform folders
flutter run --dart-define=CRONOS_URL=http://10.0.2.2:8787 \
            --dart-define=BACKEND_URL=http://10.0.2.2:5301
```

`10.0.2.2` is the host machine from the Android emulator. On the iOS simulator
use `localhost`.

## Checks

- `flutter test`: the bridge protocol, token renewal and how events are read.
  It also covers which blocks draw natively (held to payloads a real cronosd
  served, in `test/fixtures`), what a tap filters to, and the native widget
  itself.
- `scripts/live-flutter.sh`: both renderers against a real cronosd. The web
  session opens the report, renews its token and sets filters. The native
  client fetches the report, checks the choice `auto` makes, filters by a
  tapped month, and loads the rows behind a bar.
- `SHOTS=/tmp/shots flutter test test/screenshot_test.dart`: phone-sized
  pictures of the native renderer.
