import { describe, expect, test } from 'vitest'
import type { Checked, Finding, Link } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
import { brief, brokenLinks, faults, toFollow, unknowns, verdict } from './check'

const finding = (kind: string, more: Partial<Finding> = {}): Finding => ({ kind, layer: 1, name: 'p', text: '', a: 0, b: 0, bad: true, ...more })
const checked = (pane: number, findings: Finding[] | null, more: Partial<Checked> = {}): Checked => ({ pane, problem: '', findings, headings: null, unsure: 0, apart: 0, left: 0, ...more })

describe('what was found', () => {
  test('is put together over the panes, and described by the worst', () => {
    const all = [
      checked(1, [finding('faint', { layer: 4, a: 3.1, b: 4.5, text: 'Rye' }), finding('faint', { layer: 5, a: 2.2, b: 4.5, text: 'Brioche' })]),
      checked(2, [finding('faint', { layer: 9, a: 4.4, b: 4.5 })]),
    ]
    expect(faults(all)).toEqual([
      { key: 'faint|p|true', kind: 'faint', name: 'p', text: 'Brioche', bad: true, about: 'The text is too faint: 2.2:1, and it needs 4.5:1.', places: [{ pane: 1, layers: [4, 5] }, { pane: 2, layers: [9] }] },
    ])
  })

  test('has what is only worth a look last, and what breaks the page first', () => {
    const all = [checked(1, [finding('small', { a: 80, b: 30, bad: false }), finding('small', { a: 20, b: 18 }), finding('lang'), finding('wide', { a: 700, b: 390 })])]
    expect(faults(all).map(({ about }) => about)).toEqual([
      'The page scrolls sideways. This is 700 wide, and there is room for 390.',
      '20 × 18 is too small for a finger. 44 each way is comfortable.',
      "The page doesn't say what language it is in. Add a lang to its html.",
      '80 × 30 is small for a finger. 44 each way is comfortable.',
    ])
  })

  test('keeps headings apart that go wrong in their own ways', () => {
    const all = [checked(1, [finding('heading', { name: 'h4', a: 4, b: 2, text: 'Rye' }), finding('heading', { name: 'h4', a: 4, b: 1, text: 'Hours' }), finding('heading', { name: 'h2', a: 2, bad: false })])]
    expect(faults(all).map(({ about }) => about)).toEqual(['The headings go from h2 to h4.', 'The headings go from h1 to h4.', 'The first heading is an h2, not an h1.'])
  })

  test('says what is wrong with roles, ARIA and ids', () => {
    const all = [checked(1, [
      finding('faint', { a: 2.8, b: 4.5, what: '#767676' }), finding('role', { what: 'buton' }), finding('unfit', { what: 'aria-expanded generic' }), finding('unfit', { what: 'aria-checked button' }),
      finding('needs', { what: 'aria-checked checkbox' }), finding('lost', { what: 'for nowhere' }), finding('lost', { what: 'aria-controls menu', bad: false }), finding('main', { a: 0, bad: false }),
    ])]
    expect(faults(all).map(({ about }) => about)).toEqual([
      'The text is too faint: 2.8:1, and it needs 4.5:1. The nearest colour that passes is #767676.', 'There is no role called buton.',
      'aria-expanded does nothing here, because the element has no role.', 'aria-checked does nothing for its role, which is button.', 'Its role is checkbox, and that says nothing without aria-checked.',
      'Its for leads to nowhere, and nothing has that id.', 'Its aria-controls leads to menu, and nothing here now has that id.', 'The page has no main part to skip to. Put what it is about in a main.',
    ])
    expect(faults(all)[0].colour).toBe('#767676')
  })

  test('says what could not be told', () => {
    const all = [checked(1, null, { problem: 'crashed' }), checked(2, [], { unsure: 1, apart: 2 }), checked(3, [], { unsure: 3, problem: 'busy' })]
    expect(unknowns(all, (pane) => pane * 100)).toEqual([
      "The 100 pane crashed, so it wasn't looked at.",
      "The 300 pane didn't answer in time, so it wasn't looked at.",
      '3 texts lie over a picture or an effect. Look at them yourself.',
      "2 frames from other sites weren't looked at.",
    ])
    expect(unknowns([checked(1, [])], (pane) => pane)).toEqual([])
  })
})

describe('links', () => {
  const link = (address: string, more: Partial<Link> = {}): Link => ({ address, problem: '', layers: [1], name: 'a', text: 'Go', ...more })

  test('are only broken if that is sure', () => {
    const of = (status: number, problem = '') => verdict({ status, problem })
    expect([200, 204, 304].map((status) => of(status))).toEqual(['works', 'works', 'works'])
    expect([404, 410, 500, 503].map((status) => of(status))).toEqual(['broken', 'broken', 'broken', 'broken'])
    expect([401, 403, 405, 429, 999].map((status) => of(status))).toEqual(Array(5).fill('unsure'))
    expect(['nowhere', 'certificate', 'unreachable', 'slow'].map((problem) => of(0, problem))).toEqual(['broken', 'broken', 'broken', 'unsure'])
  })

  test('are followed once, and listed with every pane they are in', () => {
    const all = [
      { pane: 1, problem: '', left: 0, links: [link('https://a.example/x', { layers: [3, 4] }), link('https://a.example/#gone', { problem: 'part' })] },
      { pane: 2, problem: '', left: 0, links: [link('https://a.example/x', { layers: [8] }), link('https://b.example/')] },
      { pane: 3, problem: 'crashed', left: 0, links: null },
    ]
    expect(toFollow(all)).toEqual(['https://a.example/x', 'https://b.example/'])
    expect(brokenLinks(all, new Map()).map(({ about }) => about)).toEqual(['The link leads to #gone, and nothing on the page is called that.'])
    const answers = new Map([['https://a.example/x', { status: 404, problem: '' }], ['https://b.example/', { status: 0, problem: 'nowhere' }]])
    const [one, , other] = brokenLinks(all, answers)
    expect(one).toMatchObject({ about: 'The link is broken. a.example/x answered 404.', places: [{ pane: 1, layers: [3, 4] }, { pane: 2, layers: [8] }] })
    expect(other.about).toBe('The link is broken. There is no site of that name: b.example.')
  })

  test('are written short', () => {
    expect(brief('https://www.bakery.example/')).toBe('bakery.example')
    expect(brief(`https://a.example/${'x'.repeat(100)}`)).toHaveLength(70)
  })
})
