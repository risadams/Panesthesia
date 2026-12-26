import { describe, expect, test } from 'vitest'
import type { Fault } from './check'
import { allAsMarkdown, oneAsMarkdown, plainAddress } from './report'

const seen = [
  { pane: 1, width: 1280, address: 'https://bakery.example/menu?token=secret#top' },
  { pane: 2, width: 390, address: 'https://bakery.example/menu?token=secret' },
  { pane: 3, width: 390, address: 'https://bakery.example/menu' },
]
const faint: Fault = {
  key: 'faint', kind: 'faint', name: 'p.faint', text: 'Rye `and` @everyone\n<b>bread</b>', bad: true, about: 'The text is too faint: 2.2:1, and it needs 4.5:1.',
  places: [{ pane: 1, layers: [4] }, { pane: 2, layers: [5, 6] }],
}

describe('an address in a report', () => {
  test('has nothing in it that may be secret', () => {
    expect(plainAddress('https://ada:pass@bakery.example/menu/rye?token=1&x=2#top')).toBe('https://bakery.example/menu/rye')
    expect(plainAddress('https://bakery.example/#access_token=1')).toBe('https://bakery.example/')
    expect(plainAddress('https://bakery.example/#/menu/rye?token=1#x')).toBe('https://bakery.example/#/menu/rye')
    expect(plainAddress('https://bakery.example/@ada')).toBe('https://bakery.example/@ada')
  })
})

test('one fault says what, where, at which widths and on which page', () => {
  expect(oneAsMarkdown(faint, seen)).toBe(`**The text is too faint: 2.2:1, and it needs 4.5:1.**

- Element: \`p.faint\`, 2 times
- Its words: \`Rye 'and' @everyone <b>bread</b>\`
- Widths: 390, 1280
- Page: <https://bakery.example/menu>
`)
})

test('panes on other pages are told apart', () => {
  const apart = [seen[0], { pane: 2, width: 390, address: 'https://bakery.example/hours' }]
  expect(oneAsMarkdown(faint, apart)).toContain('- Page: <https://bakery.example/menu> at 1280\n- Page: <https://bakery.example/hours> at 390\n')
})

test('a report has all of it, and what could not be told', () => {
  const link: Fault = {
    key: 'link', kind: 'link', name: 'a', text: 'Go', bad: true, about: 'The link is broken. bakery.example/gone?token=secret answered 404.',
    link: { address: 'https://bakery.example/gone?token=secret', about: 'The link is broken. It answered 404.' }, places: [{ pane: 1, layers: [9] }],
  }
  const report = allAsMarkdown([faint, link], ["1 frame from another site wasn't looked at."], seen)
  expect(report).not.toContain('secret')
  expect(report).toContain('# What needs a look\n\n- Page: <https://bakery.example/menu>\n- Looked at: 390, 1280 wide\n')
  expect(report).toContain('## The link is broken. It answered 404.\n\n- Element: `a`\n- Its words: `Go`\n- Leads to: `https://bakery.example/gone`\n- Widths: 1280\n')
  expect(report).toContain("## What couldn't be told\n\n- 1 frame from another site wasn't looked at.\n")
  expect(allAsMarkdown([], [], seen)).toContain("Nothing was found. That doesn't mean that nothing is wrong.")
})
