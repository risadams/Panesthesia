import { expect, test } from 'vitest'
import type { Pane } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
import { told } from './settings'

const pane = (more: Partial<Pane> = {}): Pane => ({ id: 1, width: 390, height: 844, touch: true, scheme: '', motion: '', agent: '', ...more }) as Pane
const all = (more?: Partial<Pane>) => Object.values(told).map((say) => say(pane(more)))

test('a pane with nothing set says so in every group', () => {
  expect(all()).toEqual(['As this computer', 'As this computer', 'As installed', 'Nothing', 'As the others'])
})

test('each group says what is set in it', () => {
  expect(all({ scheme: 'dark', motion: 'reduce', contrast: 'more', print: true, language: 'ar-EG', rtl: true, zone: 'Africa/Cairo', place: '30.04, 31.24', agent: 'iphone', network: 'slower', slowed: 4, notch: 47, keys: true, own: 'example.com', session: 'Anna' })).toEqual([
    'Dark colours, less motion, more contrast, laid out for print',
    'Arabic (Egypt), right to left, Africa/Cairo, Cairo',
    'Safari on an iPhone, 3G, 4× slower',
    'A notch, a keyboard',
    'example.com, signed in as Anna',
  ])
})

test('what is not known by a name is given as it is', () => {
  expect(told.where(pane({ language: 'eo', place: '1, 2' }))).toBe('eo, 1, 2')
  expect(told.own(pane({ own: 'example.com', stays: true }))).toBe('Stays at example.com')
  expect(told.browser(pane({ network: 'none' }))).toBe('As installed, no network')
})
