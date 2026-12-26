import { expect, test } from 'vitest'
import type { Walked } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
import { howItEnded, siteAsMarkdown, siteFaults, whyNot } from './site'

const finding = (kind: string, name: string, more = {}) => ({ kind, layer: 1, name, text: '', a: 0, b: 0, bad: true, ...more })
const checked = (pane: number, ...findings: unknown[]) => ({ pane, problem: '', findings, headings: [], unsure: 0, apart: 0, left: 0 })
const page = (path: string, more: object) => ({ address: `https://shop.example${path}`, problem: '', status: 200, found: [], known: 3, done: false, why: '', refused: 0, left: 0, ...more }) as unknown as Walked
const walked = [
  page('/', { found: [checked(1, finding('picture', 'img.logo')), checked(2, finding('picture', 'img.logo'), finding('wide', 'table', { a: 500, b: 400 }))] }),
  page('/about?who=ann', { found: [checked(2, finding('picture', 'img.logo'))] }),
  page('/gone', { problem: 'status', status: 404 }),
]
const widthOf = (pane: number) => ({ 1: 390, 2: 1200 })[pane] ?? 0

test('what is alike on several pages is one fault, with its pages and widths', () => {
  const found = siteFaults(walked, widthOf)
  expect(found.map(({ name, pages }) => [name, pages.map(({ address, widths }) => [new URL(address).pathname, widths])])).toEqual([
    ['img.logo', [['/', [390, 1200]], ['/about', [1200]]]],
    ['table', [['/', [1200]]]],
  ])
})

test('the report names the pages, and nothing that may be secret', () => {
  const report = siteAsMarkdown(siteFaults(walked, widthOf), walked, 'https://shop.example/?key=1')
  expect(report).toContain('- Site: <https://shop.example>')
  expect(report).toContain('- Looked at: 2 pages')
  expect(report).toContain('- On 2 pages:\n  - <https://shop.example/> at 390, 1200\n  - <https://shop.example/about> at 1200')
  expect(report).toContain('- <https://shop.example/gone> answered 404')
  expect(report).not.toMatch(/ann|key=/)
})

test('it says how it ended, and why a page was left out', () => {
  expect(howItEnded(page('', { refused: 1, left: 2 }), 1)).toEqual([
    'Done after 1 page.',
    '2 more are known. Let it look at more pages to reach them.',
    "1 page was left alone, because the site's robots.txt asks for that. Write a list to look at it anyway.",
  ])
  expect(howItEnded(page('', { why: 'stopped' }), 4)).toEqual(['Stopped after 4 pages.'])
  expect(howItEnded(page('', { why: 'sitemap' }), 0)[0]).toContain('no sitemap')
  expect(whyNot(page('/x', { problem: 'elsewhere' }))).toBe('leads to another site')
})
