import { expect, test } from 'vitest'
import { siteOf, strayed } from './own'

const local = 'http://localhost:5173/menu?day=2#top'

test('a pane is where the others are, on its own site or not', () => {
  expect(strayed({}, local, local)).toBe('')
  expect(strayed({}, 'http://localhost:5173/menu?day=2', local)).toBe('')
  expect(strayed({}, 'http://localhost:5173/hours', local)).toBe('localhost:5173/hours')
  expect(strayed({ own: 'example.com' }, 'https://example.com/menu?day=2', local)).toBe('')
  expect(strayed({ own: 'example.com' }, 'https://example.com/hours', local)).toBe('example.com/hours')
  expect(strayed({ own: 'http://127.0.0.1:4000/about' }, 'http://127.0.0.1:4000/menu?day=2', local)).toBe('')
  expect(strayed({ own: 'example.com', stays: true }, 'https://example.com/hours', local)).toBe('')
  expect(strayed({}, undefined, local)).toBe('')
})

test('a site is called by its name and port', () => {
  expect(siteOf('https://example.com/about?a#b')).toBe('example.com')
  expect(siteOf(' localhost:3000')).toBe('localhost:3000')
})
