/**
 * Strips the comments from the chart stylesheet as it is bundled, and the
 * whitespace that only set them out.
 *
 * The stylesheet is a string — see src/styles.ts — so a minifier leaves every
 * comment inside it alone, and there are a lot of them, because each rule says
 * what it is for. They were most of the embed's growth from 31.7 KB to 35.8:
 * 11 KB of prose shipped to every customer's customer, read by nobody. They
 * stay in the source, where they are for.
 *
 * The indentation and line breaks that lay the rules out went the same way
 * for the distribution charts, 0.5 KB: a run of whitespace becomes one space,
 * and none is kept beside a brace, a semicolon or a comma, or after a colon.
 * That is safe because of what is left alone — the space before a colon,
 * since `a :hover` and `a:hover` select different things; the one before a
 * brace that follows a `$`, which would open an interpolation; and
 * everything inside a template's `${…}`, which is code rather than CSS. No
 * quoted string in the sheet holds a colon or a run of spaces.
 *
 * Only that file: nothing else in it is text the browser parses as CSS.
 */
export function chartSheet() {
  return {
    name: 'cronos-chart-sheet',
    transform(code: string, id: string) {
      if (!id.replace(/\\/g, '/').endsWith('/charts/src/styles.ts')) return null
      return { code: squeezeSheet(code.replace(/\/\*[\s\S]*?\*\//g, '')), map: null }
    },
  }
}

/** The CSS template literals in source, whitespace collapsed. */
export function squeezeSheet(code: string): string {
  return code.replace(/(const (?:LIGHT|DARK|sheet) = `)([\s\S]*?)(\n`)/g, (_, open: string, body: string, close: string) => {
    const held: string[] = []
    const kept = holdInterpolations(body, held)
    const squeezed = kept.trim().replace(/\s+/g, ' ').replace(/ ?([{};,]) ?/g, '$1').replace(/: /g, ':')
      // `$SCOPE$ {` squeezed would open an interpolation.
      .replace(/\$\{/g, '$ {')
    return open + squeezed.replace(/\u0000(\d+)\u0000/g, (_m, i: string) => held[Number(i)] ?? '') + close
  })
}

/** Replaces each `${…}` in a template body with a marker, keeping the original. */
function holdInterpolations(body: string, held: string[]): string {
  let out = ''
  for (let i = 0; i < body.length; i++) {
    if (body[i] !== '$' || body[i + 1] !== '{') {
      out += body[i]
      continue
    }
    let depth = 0
    let j = i + 1
    for (; j < body.length; j++) {
      if (body[j] === '{') depth++
      else if (body[j] === '}' && --depth === 0) break
    }
    out += `\u0000${held.length}\u0000`
    held.push(body.slice(i, j + 1))
    i = j
  }
  return out
}
