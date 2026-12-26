import { expect, test } from 'vitest'
import type { Icon, Manifest } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
import { iconNote, manifestRows, pieces } from './structured'

const block = (what: unknown, from = 'JSON-LD') => ({ from, text: typeof what === 'string' ? what : JSON.stringify(what), cut: false })
const one = (what: unknown) => pieces([block(what)])[0]

test('what a kind lacks is told, and one of several is enough', () => {
  expect(one({ '@type': 'Product', name: 'Rye' })).toMatchObject({ type: 'Product', name: 'Rye', as: 'a product', needs: ['offers or review or aggregateRating'] })
  expect(one({ '@type': 'https://schema.org/Product', name: 'Rye', offers: { price: 0 } }).needs).toEqual([])
  expect(one({ '@type': ['Bakery', 'Store'], name: 'Corner' })).toMatchObject({ type: 'Bakery, Store', as: 'a business near by', needs: ['address'] })
  expect(one({ '@type': 'BreadcrumbList', itemListElement: [{ position: 1, name: 'Home' }, { position: 2 }] }).needs).toEqual(['itemListElement.name or itemListElement.item.name'])
})

test('a kind that results have no form for lacks nothing', () => {
  expect(one({ '@type': 'FAQPage' })).toMatchObject({ type: 'FAQPage', as: undefined, needs: [], better: [] })
})

test('things in a graph are read by themselves, and find each other by name', () => {
  const all = pieces([block({ '@graph': [{ '@type': 'Article', headline: 'Warm', author: { '@id': '#kim' } }, { '@type': 'Person', '@id': '#kim', name: 'Kim' }] })])
  expect(all.map(({ type }) => type)).toEqual(['Article', 'Person'])
  expect(all[0].better).toEqual(['image', 'datePublished'])
})

test('what cannot be read comes first, and says why', () => {
  const all = pieces([block({ '@type': 'Recipe' }), block('{"@type": "Bakery",}'), block({ name: 'Rye' }), block([])])
  expect(all.map(({ problem }) => problem?.split('.')[0])).toEqual(["It isn't JSON that can be read", 'There is nothing in it', undefined, "It doesn't say what it is, with @type"])
})

const icon = (more: Partial<Icon> = {}): Icon => ({ address: 'a.png', sizes: '192x192', purpose: '', problem: '', status: 200, width: 192, height: 192, ...more })
const manifest = (more: Partial<Manifest> = {}): Manifest => ({
  address: 'https://a.example/m', problem: '', faults: [], name: 'Corner', short: 'Corner', start: '/', display: 'standalone', theme: '#fff', back: '#fff', icons: [icon(), icon({ sizes: '512x512', width: 512, height: 512 })], ...more,
})
const wrong = (more: Partial<Manifest>) => manifestRows(manifest(more)).filter((row) => row.wrong).map(({ tag, note }) => note && `${tag}: ${note}`)

test('a site that can be installed has nothing wrong', () => {
  expect(wrong({})).toEqual([])
  expect(wrong({ icons: [icon({ sizes: 'any', width: 0, height: 0 })] })).toEqual([])
})

test('what stops a site from being installed is told', () => {
  expect(wrong({ name: '', short: '', display: 'browser', icons: [icon(), icon({ width: 0, height: 0, sizes: '512x512', problem: 'status', status: 404 })] })).toEqual([
    'name: The site needs a name to be installed', 'display: Browsers offer to install a site that is standalone, fullscreen or minimal-ui', 'icons: None that works is 512 × 512 or larger',
  ])
})

test('an icon that is another size than it says is a fault', () => {
  expect(iconNote(icon())).toEqual({ note: '192 × 192', wrong: false })
  expect(iconNote(icon({ sizes: '512x512' }))).toEqual({ note: "It's 192 × 192, not 512x512", wrong: true })
  expect(iconNote(icon({ problem: 'status', status: 404 }))).toEqual({ note: 'The server answers 404', wrong: true })
})
