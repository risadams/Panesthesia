import { expect, test } from 'vitest'
import { heights, reasonOf } from './stacking'

test('sheets that do not touch lie side by side, and the others on top of each other', () => {
  const box = (x: number, width: number) => ({ box: { x, y: 0, width, height: 10 } })
  expect(heights([box(0, 100), box(0, 40), box(50, 50), box(30, 30), box(90, 10)])).toEqual([0, 1, 1, 2, 2])
})

test('why it is a sheet is said in words', () => {
  expect(reasonOf({ why: 'z-index', z: '5' })).toBe('z-index 5')
  expect(reasonOf({ why: 'position', z: '' })).toBe('fixed or sticky')
  expect(reasonOf({ why: 'opacity', z: '' })).toBe('by its opacity')
  expect(reasonOf({ why: '', z: '9' })).toBe('z-index 9, which does nothing here')
})
