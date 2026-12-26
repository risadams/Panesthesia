import { expect, test } from 'vitest'
import { barbs, centred, covered, meant, nudged, type Mark } from './marking'

const mark = (more: Partial<Mark> = {}): Mark => ({ kind: 'box', x: 10, y: 10, width: 50, height: 40, text: '', ...more })
const size = { width: 100, height: 80 }

test('a mark covers the same part, whichever way it was drawn', () => {
  expect(covered(mark(), size)).toEqual({ x: 10, y: 10, width: 50, height: 40 })
  expect(covered(mark({ x: 60, y: 50, width: -50, height: -40 }), size)).toEqual({ x: 10, y: 10, width: 50, height: 40 })
  expect(covered(mark({ width: 500, height: -500 }), size)).toEqual({ x: 10, y: 0, width: 90, height: 10 })
})

test('the keys move a mark, and with Shift they size it, within the picture', () => {
  expect(nudged(mark(), 'ArrowRight', false, size)).toMatchObject({ x: 18, width: 50 })
  expect(nudged(mark({ x: 2 }), 'ArrowLeft', false, size)).toMatchObject({ x: 0 })
  expect(nudged(mark(), 'ArrowDown', true, size)).toMatchObject({ y: 10, height: 48 })
  expect(nudged(mark({ width: 88 }), 'ArrowRight', true, size)).toMatchObject({ width: 90 })
  expect(nudged(mark(), 'a', false, size)).toBeUndefined()
})

test('one that is added with a key is in the middle', () => {
  expect(centred('blur', { width: 400, height: 300 })).toEqual({ kind: 'blur', x: 140, y: 110, width: 120, height: 80, text: '' })
})

test('a press that went nowhere marks nothing, unless it places words', () => {
  expect(meant(mark({ width: 1, height: 2 }))).toBe(false)
  expect(meant(mark({ kind: 'words', width: 0, height: 0 }))).toBe(true)
})

test('an arrow has its barbs behind its point', () => {
  for (const [x] of barbs(mark({ width: 100, height: 0 }))) expect(x).toBeLessThan(0)
})
