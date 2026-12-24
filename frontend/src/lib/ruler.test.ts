import { expect, it } from 'vitest'
import { scale } from './ruler'

it('goes from a phone to a wide screen, and further if a pane does', () => {
  const usual = scale([390, 1280])
  expect([usual.at(320), usual.at(1120), usual.at(1920)]).toEqual([0, 0.5, 1])
  expect([usual.width(0.5), usual.width(usual.at(777))]).toEqual([1120, 777])
  const further = scale([200, 2560])
  expect([further.at(200), further.at(2560)]).toEqual([0, 1])
  expect(scale([]).at(320)).toBe(0)
})
