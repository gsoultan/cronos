import { describe, expect, test } from 'bun:test'
import { readFileSync } from 'node:fs'
import { squeezeSheet } from '../build/sheet'

const source = readFileSync(new URL('../src/styles.ts', import.meta.url), 'utf8').replace(/\/\*[\s\S]*?\*\//g, '')

/** The stylesheet a module's source exports, evaluated as written. */
async function sheetOf(code: string): Promise<string> {
  const url = `data:text/javascript;base64,${Buffer.from(new Bun.Transpiler({ loader: 'ts' }).transformSync(code)).toString('base64')}`
  const mod = await import(url)
  return mod.css()
}

describe('the bundled stylesheet', () => {
  test('differs from the source only in whitespace', async () => {
    const before = await sheetOf(source)
    const after = await sheetOf(squeezeSheet(source))
    expect(after.length).toBeLessThan(before.length * 0.92)
    expect(after.replace(/\s+/g, '')).toBe(before.replace(/\s+/g, ''))
  })

  test('keeps the space that separates a descendant from its pseudo-class', () => {
    const out = squeezeSheet('const sheet = `\n.a :hover {\n  color: red;\n}\n`')
    expect(out).toBe('const sheet = `.a :hover{color:red;}\n`')
  })

  test('leaves interpolations alone and opens none of its own', () => {
    const out = squeezeSheet('const sheet = `\n$SCOPE$ {\n  ${LIGHT}  x: 1 }\n${[1].map((s) => `a ${s} { b }`).join(\'\\n\')}\n`')
    expect(out).toContain('$SCOPE$ {')
    expect(out).toContain("${[1].map((s) => `a ${s} { b }`).join('\\n')}")
  })
})
