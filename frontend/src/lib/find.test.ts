import { expect, it } from 'vitest'
import { find, type Tool } from './find'

const tool = (name: string, at?: string, words?: string): Tool => ({ name, at, words, go: () => undefined })
const tools = [tool('Reload', 'F5', 'refresh'), tool('Dark window', '', 'theme night'), tool('Add Phone', '390 × 844'), tool('Every pane dark', '', 'night'), tool('Refresh rate')]
const names = (query: string) => find(tools, query).map(({ name }) => name)

it('finds a tool by the start of any word, in any order', () => {
  expect(names('dark')).toEqual(['Dark window', 'Every pane dark'])
  expect(names('PANE da')).toEqual(['Every pane dark'])
  expect(names('390')).toEqual(['Add Phone'])
  expect(names('ark')).toEqual([])
})

it('puts those that are called that before those that only have to do with it', () => {
  expect(names('refresh')).toEqual(['Refresh rate', 'Reload'])
})

it('has them all, in their own order, when nothing is typed', () => {
  expect(names('  ')).toEqual(tools.map(({ name }) => name))
})
