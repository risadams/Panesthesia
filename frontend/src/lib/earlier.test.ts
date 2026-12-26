import { expect, test } from 'vitest'
import type { Compared, Earlier, Pane } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
import { has, holds, told, when } from './earlier'

const compared = (more: Partial<Compared> = {}): Compared => ({ was: 1, now: 2, wasSize: { width: 4, height: 4 }, nowSize: { width: 4, height: 4 }, boxes: [], more: false, part: 0, elsewhere: false, ...more })
const box = { x: 0, y: 0, width: 8, height: 8 }

test('how much differs is told in words', () => {
  expect(told(compared())).toBe('Nothing differs.')
  expect(told(compared({ boxes: [box], part: 0.001 }))).toBe('1 part differs, less than 1% of the page.')
  expect(told(compared({ boxes: [box, box], part: 0.256, more: true, elsewhere: true }))).toBe('More than 2 parts differ, 26% of the page. It was at another address then.')
})

test('one of another day says which', () => {
  const now = new Date(2026, 11, 26, 12).getTime()
  expect(when(new Date(2026, 11, 26, 9).getTime(), now)).toMatch(/^Today at /)
  expect(when(new Date(2026, 11, 3, 9).getTime(), now)).not.toMatch(/Today|2026/)
  expect(when(new Date(2025, 11, 3, 9).getTime(), now)).toMatch(/2025/)
})

test('a pane is compared only with one of its size', () => {
  const kept: Earlier = { id: '1', at: 0, address: '', sizes: [{ width: 390, height: 844 }], bytes: 2000 }
  const pane = (width: number, height: number) => ({ width, height }) as Pane
  expect(has(kept, pane(390, 844))).toBe(true)
  expect(has(kept, pane(390, 800))).toBe(false)
  expect(holds(kept)).toBe('390. 2 kB')
})
