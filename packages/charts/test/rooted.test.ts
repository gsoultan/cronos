import { describe, expect, test } from 'bun:test'
import { rootTiles } from '../src/map/rooted'
import type { ReportPayload } from '../src/types'

const payload = (tiles: Record<string, unknown>) =>
  ({ blocks: [{ kind: 'chart', map: { tiles } }, { kind: 'text' }] }) as unknown as Pick<ReportPayload, 'blocks'>

const tilesOf = (p: Pick<ReportPayload, 'blocks'>) =>
  (p.blocks[0] as unknown as { map: { tiles: Record<string, any> } }).map.tiles

describe('rootTiles', () => {
  test("puts the server in front of the deployment's own tile paths, dark ones too", () => {
    const p = rootTiles(payload({
      url: '/v1/tiles/light/{z}/{x}/{y}.png', url2x: '/v1/tiles/light/{z}/{x}/{y}@2x.png',
      dark: { url: '/v1/tiles/dark/{z}/{x}/{y}.png' },
    }), 'https://reports.example.com/')
    const t = tilesOf(p)
    expect(t.url).toBe('https://reports.example.com/v1/tiles/light/{z}/{x}/{y}.png')
    expect(t.url2x).toBe('https://reports.example.com/v1/tiles/light/{z}/{x}/{y}@2x.png')
    expect(t.dark.url).toBe('https://reports.example.com/v1/tiles/dark/{z}/{x}/{y}.png')
  })

  test('leaves a provider\'s full URL, and a protocol-relative one, alone', () => {
    const p = rootTiles(payload({
      url: 'https://tile.openstreetmap.org/{z}/{x}/{y}.png', url2x: '//cdn.example.org/{z}/{x}/{y}@2x.png',
    }), 'https://reports.example.com')
    expect(tilesOf(p).url).toBe('https://tile.openstreetmap.org/{z}/{x}/{y}.png')
    expect(tilesOf(p).url2x).toBe('//cdn.example.org/{z}/{x}/{y}@2x.png')
  })

  test('on the same origin a path stays a path', () => {
    expect(tilesOf(rootTiles(payload({ url: '/v1/tiles/light/{z}/{x}/{y}.png' }), '')).url)
      .toBe('/v1/tiles/light/{z}/{x}/{y}.png')
  })
})
