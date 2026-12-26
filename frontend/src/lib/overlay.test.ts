import { expect, test } from 'vitest'
import { columns, isNothing, nothing, number, usualGrid } from './overlay'

test('columns share the room that is left, in the middle of the pane', () => {
  expect(columns({ columns: 4, gutter: 10, margin: 5, most: 0 }, 400)).toEqual([0, 1, 2, 3].map((i) => ({ x: 5 + i * 100, width: 90 })))
  expect(columns({ columns: 2, gutter: 0, margin: 0, most: 200 }, 1000)).toEqual([{ x: 400, width: 100 }, { x: 500, width: 100 }])
  expect(columns({ columns: 12, gutter: 40, margin: 20, most: 0 }, 390)).toEqual([])
})

test('every width begins with a grid that has room in it', () => {
  for (const width of [200, 390, 768, 1280, 4000]) expect(columns(usualGrid(width), width).length).toBe(usualGrid(width).columns)
})

test('a number stays within its limits, and an empty field says nothing', () => {
  expect(number('7', 1, 5)).toBe(5)
  expect(number('-3', -10, 5)).toBe(-3)
  expect(number('', 0, 5)).toBeUndefined()
  expect(number('-', 0, 5)).toBeUndefined()
})

test('a pane with nothing laid over it is known for that', () => {
  expect(isNothing(undefined)).toBe(true)
  expect(isNothing(nothing())).toBe(true)
  expect(isNothing({ ...nothing(), guides: [{ down: true, at: 4 }] })).toBe(false)
})
