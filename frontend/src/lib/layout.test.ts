import { describe, expect, it } from 'vitest'
import { BELOW, CAPTION, EDGE, fit, focused, GAP, LEAST, NARROWEST, pack, step } from './layout'

const phone = { width: 400, height: 800 }
const wide = { width: 1600, height: 1000 }

describe('the canvas', () => {
  it('has nothing on it that would start a pane between two pixels', () => {
    for (const length of [EDGE, GAP, CAPTION, BELOW, NARROWEST]) expect(length % 4).toBe(0)
  })

  it('wraps panes to the room there is', () => {
    expect(pack([phone, phone, phone], 0.5, 1000, false)).toEqual({ width: 660, height: 472 })
    expect(pack([phone, phone, phone], 0.5, 640, false)).toEqual({ width: 432, height: 944 })
    expect(pack([phone, phone, phone], 0.5, 640, true)).toEqual({ width: 660, height: 472 })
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
