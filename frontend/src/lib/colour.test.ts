import { expect, it } from 'vitest'
import { contrast, enough, fromHex, ratioOf, WAYS, type Colour } from './colour'

const all = (colour: Colour) => Object.values(WAYS).map((way) => way(colour))

it('writes a colour in each way', () => {
  expect(all([255, 0, 0])).toEqual(['#ff0000', 'rgb(255 0 0)', 'hsl(0 100% 50%)', 'oklch(62.8% 0.258 29.2)'])
  expect(all([200, 16, 64])).toEqual(['#c81040', 'rgb(200 16 64)', 'hsl(344 85% 42%)', expect.stringMatching(/^oklch\(5\d(\.\d)?% 0\.2\d+ 1\d(\.\d)?\)$/)])
  expect(all([255, 255, 255])).toEqual(['#ffffff', 'rgb(255 255 255)', 'hsl(0 0% 100%)', 'oklch(100% 0 0)'])
  expect(all([0, 0, 0])).toEqual(['#000000', 'rgb(0 0 0)', 'hsl(0 0% 0%)', 'oklch(0% 0 0)'])
})

it('reads what the panes send, and short ones', () => {
  expect(fromHex('#12a45f')).toEqual([18, 164, 95])
  expect(fromHex('abc')).toEqual([170, 187, 204])
  expect(fromHex('#12')).toBeUndefined()
})

it('says what a contrast is enough for', () => {
  expect(contrast([0, 0, 0], [255, 255, 255])).toBeCloseTo(21)
  expect(ratioOf(contrast([118, 118, 118], [255, 255, 255]))).toBe('4.54:1')
  expect(ratioOf(contrast([119, 119, 119], [255, 255, 255]))).toBe('4.47:1')
  expect([21, 5, 4.4999, 2.9].map((ratio) => enough(ratio).slice(0, 16))).toEqual(['Enough for any t', 'Enough for any t', 'Enough for large', 'Too faint for te'])
})
