import { describe, expect, test } from 'vitest'
import type { Checked, Finding } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
import { faults, unknowns } from './check'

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
