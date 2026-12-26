import { describe, expect, it } from 'vitest'
import { BELOW, CAPTION, drawn, EDGE, fit, fitting, focused, GAP, LEAST, lie, NARROWEST, pack, reach, spotOf, spread, step, written } from './layout'

const phone = { width: 400, height: 800 }
const wide = { width: 1600, height: 1000 }

describe('the canvas', () => {
  it('has nothing on it that would start a pane between two pixels', () => {
    for (const length of [EDGE, GAP, CAPTION, BELOW, NARROWEST]) expect(length % 4).toBe(0)
  })

  it('wraps panes to the room there is', () => {
    expect(pack([phone, phone, phone], 0.5, 1000, false)).toEqual({ width: 648, height: 472 })
    expect(pack([phone, phone, phone], 0.5, 640, false)).toEqual({ width: 424, height: 944 })
    expect(pack([phone, phone, phone], 0.5, 640, true)).toEqual({ width: 648, height: 472 })
    expect(pack([], 1, 640, false)).toEqual({ width: 0, height: 0 })
  })

  it('gives a narrow pane the room its caption needs', () => {
    expect(pack([phone], 0.1, 1000, false).width).toBe(NARROWEST)
  })

  it('finds the largest zoom at which all of them show', () => {
    const room = { width: 1200, height: 700 }
    for (const row of [false, true]) {
      const zoom = fit([phone, wide, phone], room, row)
      const all = pack([phone, wide, phone], zoom, room.width, row)
      expect(all.width <= room.width && all.height <= room.height).toBe(true)
      const larger = pack([phone, wide, phone], zoom + 0.01, room.width, row)
      expect(larger.width <= room.width && larger.height <= room.height).toBe(false)
    }
    expect(fit([phone], { width: 4000, height: 4000 }, false)).toBe(1)
    expect(fit([], room, false)).toBe(1)
    expect(fit(Array.from({ length: 90 }, () => wide), room, false)).toBe(LEAST)
  })

  it('steps through the tens', () => {
    expect([step(0.37, true), step(0.37, false), step(0.5, true), step(0.5, false)]).toEqual([0.4, 0.3, 0.6, 0.4])
    expect([step(2, true), step(0.1, false), step(0.7, false), step(0.3, true)]).toEqual([2, 0.1, 0.6, 0.4])
  })

  it('gives one pane all of it, or its own width and all the height', () => {
    const room = { width: 800, height: 600 }
    expect(focused(phone, room, false)).toEqual({ width: 800, height: 600, zoom: 1 })
    expect(focused(phone, room, true)).toEqual({ width: 400, height: 600, zoom: 1 })
    expect(focused(wide, room, true)).toEqual({ width: 1600, height: 1200, zoom: 0.5 })
  })
})

describe('a canvas that is laid out freely', () => {
  it('knows where a pane was put, and nothing else', () => {
    expect(['120,40', '0,0', undefined, '', '1', '-1,2', '1.5,2'].map((spot) => spotOf({ spot }))).toEqual([{ x: 120, y: 40 }, { x: 0, y: 0 }, ...Array(5).fill(undefined)])
    expect([written({ x: 1.4, y: -3 }), written({ x: 1e9, y: 12.6 })]).toEqual(['1,0', '20000,13'])
  })

  it('puts one that is nowhere to the right of the rest', () => {
    expect(spread([phone, { ...wide, spot: '100,300' }, phone])).toEqual([{ x: 1748, y: 0 }, { x: 100, y: 300 }, { x: 2196, y: 0 }])
    expect(spread([])).toEqual([])
  })

  it('begins as the panes lay, and shows all of them as before', () => {
    const room = { width: 1200, height: 700 }
    const panes = [phone, wide, phone]
    const zoom = fit(panes, room, false)
    const { spots, ...all } = lie(panes, zoom, room.width, false)
    const put = panes.map((pane, i) => ({ ...pane, spot: written({ x: Math.ceil(spots[i].x / zoom), y: Math.ceil(spots[i].y / zoom) }) }))
    expect(spread(put).map((spot) => drawn(spot, zoom))).toEqual(spots.map(({ x, y }) => ({ x: Math.floor(x / 4) * 4, y: Math.floor(y / 4) * 4 })))
    const size = reach(panes, spread(put), zoom)
    expect(size.width <= all.width && size.height <= all.height).toBe(true)
    expect(fitting(room, (at) => reach(panes, spread(put), at))).toBeGreaterThanOrEqual(zoom)
  })
})
