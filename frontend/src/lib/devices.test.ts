import { expect, it } from 'vitest'
import { DEVICES, nameOf, ofDevice, ownSize } from './devices'

it('names a pane after the device it is the size of', () => {
  expect(nameOf({ width: 390, height: 844, scheme: '' })).toBe('Phone')
  expect(nameOf({ width: 844, height: 390, scheme: '' })).toBe('Phone, on its side')
  expect(nameOf({ width: 1280, height: 800, scheme: 'dark' })).toBe('Laptop, dark')
  expect(nameOf({ width: 800, height: 1280, scheme: '' })).toBe('800 × 1280')
  expect(nameOf({ width: 390, height: 844, scheme: 'dark', network: 'slower', slowed: 4 })).toBe('Phone, dark, 3G, 4× slower')
  expect(nameOf({ width: 390, height: 844, scheme: '', network: '', slowed: 1 })).toBe('Phone')
  const names = DEVICES.flatMap(({ all }) => all.map(({ pane }) => nameOf(pane)))
  expect(new Set(names).size).toBe(names.length)
})

it('gives a narrow pane a touch screen', () => {
  expect([ownSize(640, 900).touch, ownSize(1100, 800).touch]).toEqual([true, false])
})

it('gives a pane the density that such a device mostly has', () => {
  expect([ownSize(375, 800).density, ownSize(640, 900).density, ownSize(1100, 800).density]).toEqual([3, 2, 1])
  expect(ofDevice({ name: 'Mine', width: 800, height: 390, touch: true }).density).toBe(3)
})
