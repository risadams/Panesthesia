import { expect, test } from 'vitest'
import { matching, understand, withNewest } from './recent'

const ten = Array.from({ length: 10 }, (_, i) => `http://localhost:${5000 + i}/`)

test('the newest comes first, once, and ten are kept', () => {
  expect(withNewest([], 'http://localhost:5173/')).toEqual(['http://localhost:5173/'])
  expect(withNewest(ten, ten[3])).toEqual([ten[3], ...ten.slice(0, 3), ...ten.slice(4)])
  expect(withNewest(ten, 'https://example.com/')).toEqual(['https://example.com/', ...ten.slice(0, 9)])
})

test('a name and a password are not kept', () => {
  expect(withNewest([], 'https://me:secret@example.com/a?b')).toEqual(['https://example.com/a?b'])
  expect(withNewest(ten, 'nowhere')).toEqual(ten)
})

test('what makes no sense is left out', () => {
  expect(understand(JSON.stringify([ten[0], 3, 'javascript:alert(1)', 'http://', null, ten[1]]))).toEqual([ten[0], ten[1]])
  for (const text of [null, '', '{', '{}', '"http://a/"']) expect(understand(text)).toEqual([])
})

test('typing finds them by any part', () => {
  expect(matching(['http://localhost:5173/Menu', 'https://example.com/'], ' menu ')).toEqual(['http://localhost:5173/Menu'])
  expect(matching(ten, '')).toEqual(ten)
})
