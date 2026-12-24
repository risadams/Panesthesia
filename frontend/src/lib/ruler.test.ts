import { describe, expect, it } from 'vitest'
import { spell, steps } from './ruler'

describe("a pane's ruler", () => {
  it('counts in larger steps the smaller the pane is drawn', () => {
    expect([2, 1, 0.5, 0.29, 0.1, 0.02].map((scale) => steps(scale).number)).toEqual([50, 50, 100, 200, 500, 1000])
    for (const scale of [2, 1, 0.5, 0.29, 0.1]) {
      const { number, tick } = steps(scale)
      expect(number % tick).toBe(0)
      expect(tick * scale).toBeGreaterThanOrEqual(5)
    }
  })

  it('has its own numbers where the site changes nowhere', () => {
    expect(spell(390, 1, [])).toEqual({ sides: [], numbers: [50, 100, 150, 200, 250, 300] })
    expect(spell(390, 0.29, [])).toEqual({ sides: [], numbers: [200] })
  })

  it('leaves out its own number where a mark needs the room', () => {
    expect(spell(1280, 0.5, [640])).toEqual({ sides: ['after'], numbers: [100, 200, 300, 400, 500, 800, 900, 1000, 1100] })
    expect(spell(1280, 0.5, [600]).numbers).not.toContain(600)
  })

  it("puts a mark's number before it at the end, or beside another", () => {
    expect(spell(1024, 0.29, [640, 1000]).sides).toEqual(['after', 'before'])
    expect(spell(640, 0.5, [640]).sides).toEqual(['before'])
    expect(spell(1920, 0.5, [1000, 1024]).sides).toEqual(['before', 'after'])
    expect(spell(1920, 0.29, [700, 710, 720]).sides).toEqual(['before', undefined, 'after'])
  })
})
