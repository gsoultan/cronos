/**
 * What to paste to show a report inside another product.
 *
 * The Share panel's Embed tab is four short recipes, one per kind of host,
 * each with the report, the project and this server's address already filled
 * in. They are built here, as plain strings, so a test can read every one of
 * them without a browser — a snippet with the wrong prop name is the bug this
 * tab exists to prevent.
 *
 * Every recipe has the same shape: your backend signs a token for the user who
 * is signed in, and the app shows the report with it. The token is what keeps
 * one customer out of another's rows, so no recipe ever puts one in a page.
 */

export type EmbedTarget = 'flutter' | 'react' | 'web' | 'backend'
export type FlutterRenderer = 'auto' | 'native' | 'web'

export interface EmbedContext {
  /** Where cronos is, as the app will reach it. */
  endpoint: string
  report: string
  org: string
  project: string
}

export interface EmbedStep {
  title: string
  /** One line: what this step is for. */
  text: string
  code: string
  /** For the copy button's label and a screen reader. */
  language: string
  /** False for a shape to follow rather than text to paste. */
  copy?: boolean
}

export const TARGETS: { id: EmbedTarget, label: string }[] = [
  { id: 'flutter', label: 'Flutter' },
  { id: 'react', label: 'React' },
  { id: 'web', label: 'Web page' },
  { id: 'backend', label: 'Backend' },
]

export const RENDERERS: { id: FlutterRenderer, label: string, hint: string }[] = [
  { id: 'auto', label: 'Auto', hint: 'Drawn by Flutter when it can draw every chart, otherwise the web report. Recommended.' },
  { id: 'native', label: 'Native', hint: 'Drawn by Flutter in your app’s theme. A chart it cannot draw yet shows a notice.' },
  { id: 'web', label: 'Web', hint: 'The web report in a WebView: every chart and map, exactly as here.' },
]

/** The route every recipe's app calls. Yours to name; this is the one the examples use. */
export const TOKEN_ROUTE = '/api/report-token'

const quote = (s: string) => s.replace(/\\/g, '\\\\').replace(/'/g, "\\'")
const attr = (s: string) => s.replace(/&/g, '&amp;').replace(/"/g, '&quot;')

const tokenStep = (): EmbedStep => ({
  title: 'Sign a token on your backend',
  text: 'A route your app calls. It decides whose rows this user sees — the Backend tab has it.',
  code: `POST ${TOKEN_ROUTE}  →  { token, expiresAt }`,
  language: 'HTTP',
  copy: false,
})

export function embedSteps(target: EmbedTarget, ctx: EmbedContext, renderer: FlutterRenderer = 'auto'): EmbedStep[] {
  const { endpoint, report } = ctx
  switch (target) {
    case 'flutter':
      return [
        {
          title: 'Add the package',
          text: 'In pubspec.yaml.',
          code: [
            'dependencies:',
            '  cronos_flutter:',
            '    git:',
            '      url: https://github.com/gsoultan/cronos',
            '      path: packages/flutter',
          ].join('\n'),
          language: 'YAML',
        },
        tokenStep(),
        {
          title: 'Show the report',
          text: 'Anywhere in your widget tree. The token is renewed before it expires.',
          code: [
            "import 'package:cronos_flutter/cronos_flutter.dart';",
            '',
            'CronosReport(',
            `  endpoint: Uri.parse('${quote(endpoint)}'),`,
            `  report: '${quote(report)}',`,
            `  renderer: CronosRenderer.${renderer},`,
            '  tokenProvider: () async => CronosToken.fromJson(',
            `    await api.post('${TOKEN_ROUTE}'),`,
            '  ),',
            ')',
          ].join('\n'),
          language: 'Dart',
        },
      ]
    case 'react':
      return [
        {
          title: 'Install',
          text: 'The component loads the report from this server, so it always matches it.',
          code: 'npm install @cronos/react',
          language: 'Shell',
        },
        tokenStep(),
        {
          title: 'Show the report',
          text: 'The token is fetched for you, and fetched again before it expires.',
          code: [
            "import { CronosReport } from '@cronos/react'",
            '',
            '<CronosReport',
            `  endpoint="${attr(endpoint)}"`,
            `  report="${attr(report)}"`,
            '  tokenProvider={() =>',
            `    fetch('${TOKEN_ROUTE}', { method: 'POST' }).then((r) => r.json())}`,
            '/>',
          ].join('\n'),
          language: 'TSX',
        },
      ]
    case 'web':
      return [
        tokenStep(),
        {
          title: 'Load the element',
          text: 'Once per page. Add your site’s origin to CRONOS_ORIGINS on this server.',
          code: `<script type="module" src="${attr(endpoint)}/v1/embed/cronos-embed.js"></script>`,
          language: 'HTML',
        },
        {
          title: 'Place the report',
          text: 'Set the token from your backend, and set it again before it expires.',
          code: [
            `<cronos-report endpoint="${attr(endpoint)}" report="${attr(report)}"></cronos-report>`,
            '',
            '<script type="module">',
            `  const { token } = await fetch('${TOKEN_ROUTE}', { method: 'POST' }).then((r) => r.json())`,
            "  document.querySelector('cronos-report').setAttribute('token', token)",
            '</script>',
          ].join('\n'),
          language: 'HTML',
        },
      ]
    case 'backend':
      return [
        {
          title: 'Keep the embed key on your server',
          text: 'The same value as CRONOS_EMBED_KEY here. Never put it in an app or a page.',
          code: 'CRONOS_EMBED_KEY=…   # at least 32 bytes',
          language: 'Shell',
        },
        {
          title: 'Sign a token for the signed-in user',
          text: 'One HMAC-SHA256 over a JSON payload. integrations/token.ts is the whole function.',
          code: [
            "import { mintEmbedToken } from './token'",
            '',
            'const { token, expiresAt } = mintEmbedToken(process.env.CRONOS_EMBED_KEY!, {',
            `  org: '${quote(ctx.org)}',`,
            `  project: '${quote(ctx.project)}',`,
            `  report: '${quote(report)}',`,
            '  subject: user.id,',
            '  scope: { customer_id: user.customerId },  // the rows this user may read',
            '})',
          ].join('\n'),
          language: 'TypeScript',
        },
        {
          title: 'Return it from a route your app calls',
          text: 'Behind your own sign-in. The scope comes from your session, never from the request.',
          code: `POST ${TOKEN_ROUTE}  →  { token, expiresAt }`,
          language: 'HTTP',
          copy: false,
        },
      ]
  }
}
