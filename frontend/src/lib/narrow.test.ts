import { expect, it } from 'vitest'
import { has, kindOf } from './narrow'

it('finds what has every word, in any order', () => {
  expect(has('', 'anything')).toBe(true)
  expect(has('404 shop', 'http://a.test/SHOP.js', '404')).toBe(true)
  expect(has('shop 500', 'http://a.test/shop.js', '404')).toBe(false)
})

it('has a kind for whatever the browser says', () => {
  expect(['Image', 'XHR', 'Fetch', 'Document', 'Manifest', ''].map(kindOf)).toEqual(['Pictures', 'Data', 'Data', 'Pages', 'Other', 'Other'])
})
