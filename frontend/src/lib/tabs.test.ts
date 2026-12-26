import { expect, test } from 'vitest'
import { added, called, closed, MOST, moved, understand } from './tabs'

const [one, two, three] = ['http://localhost:5173/', 'http://localhost:5173/menu?a=1#b', 'https://shop.example/']

test('what was kept is read again, and what makes no sense is left out', () => {
  expect(understand(JSON.stringify({ all: [one, two], at: 1 }))).toEqual({ all: [one, two], at: 1 })
  expect(understand(JSON.stringify({ all: [one, 3, 'file:///etc', 'javascript:1', 'http://'], at: 4 }))).toEqual({ all: [one], at: 0 })
  for (const text of [null, '', '{', '[]', '3', 'null', '{"all":3,"at":"1"}']) expect(understand(text), text ?? 'nothing').toEqual({ all: [], at: 0 })
  expect(understand(JSON.stringify({ all: Array(90).fill(one), at: 80 }))).toEqual({ all: Array(MOST).fill(one), at: 0 })
})

test('the tab that shows goes where the panes go', () => {
  expect(moved({ all: [], at: 0 }, 'http://me:secret@localhost:5173/')).toEqual({ all: [one], at: 0 })
  expect(moved({ all: [one, two], at: 1 }, three)).toEqual({ all: [one, three], at: 1 })
  expect(moved({ all: [one], at: 0 }, '')).toEqual({ all: [one], at: 0 })
})

test('one is added beside the one that shows, and closed', () => {
  expect(added({ all: [one, two], at: 0 })).toEqual({ all: [one, one, two], at: 1 })
  expect(added({ all: [], at: 0 })).toEqual({ all: [], at: 0 })
  expect(added({ all: Array(MOST).fill(one), at: 0 }).all).toHaveLength(MOST)
  expect(closed({ all: [one, two, three], at: 1 }, 0)).toEqual({ all: [two, three], at: 0 })
  expect(closed({ all: [one, two, three], at: 1 }, 1)).toEqual({ all: [one, three], at: 1 })
  expect(closed({ all: [one, two, three], at: 2 }, 2)).toEqual({ all: [one, two], at: 1 })
  expect(closed({ all: [one, two, three], at: 0 }, 2)).toEqual({ all: [one, two], at: 0 })
})

test('a tab is called after its page, and its site if there are several', () => {
  expect([one, two].map((address) => called(address, [one, two]))).toEqual(['localhost:5173', '/menu?a=1#b'])
  expect([one, two, three].map((address) => called(address, [one, two, three]))).toEqual(['localhost:5173', 'localhost:5173/menu?a=1#b', 'shop.example'])
})
