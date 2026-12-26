import { expect, it } from 'vitest'
import { compare, difference, linesOf } from './source'

const told = (sent: string, now: string) => difference(compare(linesOf(sent), linesOf(now)), 1).map(({ kind, line, text }) => `${kind} ${line} ${text}`)

it('says which lines went and which came', () => {
  expect(told('a\nb\nc\nd\ne', 'a\nb\nC\nd\ne')).toEqual(['left 0 1 line is the same', 'same 2 b', 'gone 3 c', 'new 3 C', 'same 4 d', 'left 0 1 line is the same'])
  expect(told('a\nb', 'a\nx\ny\nb')).toEqual(['same 1 a', 'new 2 x', 'new 3 y', 'same 4 b'])
  expect(told('a\nx\ny\nb', 'a\nb')).toEqual(['same 1 a', 'gone 2 x', 'gone 3 y', 'same 2 b'])
  expect(told('a\nb  \n', 'a\nb\n')).toEqual([])
  expect(told('', 'a')).toEqual(['gone 1 ', 'new 1 a'])
})

it('finds what is the same between several changes', () => {
  const pairs = compare('one two three four five six'.split(' '), 'zero one three four 5 six seven'.split(' '))
  expect(pairs.filter(({ same }) => same).map(({ now }) => now?.text)).toEqual(['one', 'three', 'four', 'six'])
  expect(pairs.flatMap(({ sent }) => (sent ? [sent.line] : []))).toEqual([1, 2, 3, 4, 5, 6])
  expect(pairs.flatMap(({ now }) => (now ? [now.line] : []))).toEqual([1, 2, 3, 4, 5, 6, 7])
})

it('gets through pages that have nothing in common', () => {
  const [one, other] = ['a', 'b'].map((name) => Array.from({ length: 5000 }, (_, i) => `${name}${i}`))
  const pairs = compare(one, other)
  expect(pairs.length).toBe(5000)
  expect(pairs.some(({ same }) => same)).toBe(false)
})

it('breaks up a page that is one line', () => {
  expect(linesOf(`<p>${'x'.repeat(500)}</p><b>y</b>`).at(-1)).toBe('<b>y</b>')
  expect(linesOf('x'.repeat(2500)).map(({ length }) => length)).toEqual([1000, 1000, 500])
})
