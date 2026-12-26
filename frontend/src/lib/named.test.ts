import { expect, test } from 'vitest'
import { nameOf } from './devices'
import { foldOf, NAMED, namedLike, namedOf, turned } from './named'

const called = (typed: string) => namedLike(typed).map(({ name }) => name)

test('a device is found by its name, its maker or what it is', () => {
  expect(called('pixel 9')).toContain('Pixel 10 and 9')
  expect(called('iphone 14')).toContain('iPhone 14, 13 and 12')
  expect(called('  FOLDABLE samsung ')).toHaveLength(4)
  expect(called('tablet')).toHaveLength(4)
  expect(called('fold 7').slice(0, 2)).toEqual(['Galaxy Z Fold 7, folded', 'Galaxy Z Fold 7, open'])
  expect(called('iphone 16')).toContain('iPhone 17 and 17 Pro') // The 16 Pro is as large.
  expect(called('nokia')).toEqual([])
  expect(called('')).toHaveLength(NAMED.length)
})

test('a pane that is a device is called by its name, on its side as well', () => {
  const { pane } = NAMED.find(({ name }) => name === 'iPhone 14, 13 and 12')!
  expect(nameOf(pane)).toBe('iPhone 14, 13 and 12')
  const side = { ...pane, ...turned(pane) }
  expect(side).toMatchObject({ width: 844, height: 390, bars: 50 })
  expect(nameOf(side)).toBe('iPhone 14, 13 and 12, on its side')
  expect({ ...side, ...turned(side) }).toEqual(pane)
  expect(turned({ width: 300, height: 900, bars: 400 })).toEqual({ width: 900, height: 300, bars: 150 })
  // One that is only as large as it keeps the plain name.
  expect(nameOf({ ...pane, notch: 0, bars: 0 })).toBe('Phone')
})

test('a foldable opens and folds', () => {
  const folded = namedLike('fold 7, folded')[0]
  const open = foldOf(folded.pane)
  expect(open?.name).toBe('Galaxy Z Fold 7, open')
  expect(foldOf(open!.pane)?.name).toBe(folded.name)
  expect(foldOf(NAMED[0].pane)).toBeUndefined()
})

test('no two devices are one and the same, and Go takes each', () => {
  for (const { name, pane } of NAMED) {
    if (pane.notch || pane.bars) expect([name, 'Galaxy Z Fold 7, folded']).toContain(namedOf(pane)?.name)
    expect(pane.bars ?? 0).toBeLessThan(pane.height / 2)
    expect(pane.width).toBeGreaterThanOrEqual(200)
  }
})
