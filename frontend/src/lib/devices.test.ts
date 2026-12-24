import { expect, it } from 'vitest'
import { DEVICES, nameOf, ownSize } from './devices'

it('names a pane after the device it is the size of', () => {
  expect(nameOf({ width: 390, height: 844, scheme: '' })).toBe('Phone')
  expect(nameOf({ width: 844, height: 390, scheme: '' })).toBe('Phone, on its side')
  expect(nameOf({ width: 1280, height: 800, scheme: 'dark' })).toBe('Laptop, dark')
  expect(nameOf({ width: 800, height: 1280, scheme: '' })).toBe('800 × 1280')
  const names = DEVICES.flatMap(({ all }) => all.map(({ pane }) => nameOf(pane)))
  expect(new Set(names).size).toBe(names.length)
})

it('gives a narrow pane a touch screen', () => {
  expect([ownSize(640, 900).touch, ownSize(1100, 800).touch]).toEqual([true, false])
})
