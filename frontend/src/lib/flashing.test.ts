import { expect, test } from 'vitest'
import type { Flash } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
import { howOften, whatIsUnsure } from './flashing'

const flash: Flash = { layer: 1, name: 'div', text: '', box: { x: 10.2, y: 20, width: 300, height: 299.6 }, often: 5, red: false, bad: true }

test('how often something flashes is said with where', () => {
  expect(howOften(flash)).toBe('5 times in a second, 300 by 300 from 10, 20')
  expect(howOften({ ...flash, red: true, often: 2.5, bad: false })).toBe('2.5 times in a second, to a strong red, 300 by 300 from 10, 20')
  expect(howOften({ ...flash, bad: false })).toContain('too small to count')
})

test('it says what it can have missed', () => {
  expect(whatIsUnsure({ problem: '', seconds: 5, rate: 30, flashes: [] })).toContainEqual('It saw about 30 pictures in a second, so it can miss what flashes more than 15 times.')
  expect(whatIsUnsure({ problem: '', seconds: 5, rate: 0, flashes: [] }).join()).not.toContain('pictures in a second')
})
