import { expect, it } from 'vitest'
import type { Fetched, Request } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
import { bytes, rowsOf, sumOf, time } from './network'

const by = (pane: number, more: Partial<Fetched> = {}): Fetched => ({ pane, state: 'done', why: '', status: 200, size: 1200, cached: false, began: 0, took: 10, ...more })
const request = (id: number, ...all: Fetched[]): Request => ({ id, method: 'GET', address: `http://a.test/${id}`, name: String(id), kind: 'Script', by: all })

it('writes sizes and times', () => {
  expect([0, 999, 1000, 12_345, 999_499, 999_500, 1_800_000].map(bytes)).toEqual(['0 B', '999 B', '1 kB', '12.3 kB', '999 kB', '1 MB', '1.8 MB'])
  expect([0.4, 7.4, 999.4, 999.6, 1234, 12_340].map(time)).toEqual(['<1 ms', '7 ms', '999 ms', '1.00 s', '1.23 s', '12.3 s'])
})

it('says of a request what came of it in all the panes', () => {
  const [same, differs, cached, waits] = rowsOf([
    request(1, by(1), by(2)),
    request(2, by(1, { status: 404, size: 200, began: 50, took: 50 }), by(2, { began: 20, took: 30 })),
    request(3, by(1, { cached: true, size: 0 })),
    request(4, by(1, { state: 'waiting', status: 0, size: 0, took: 0 }), by(2, { state: 'failed', status: 0, size: 0 })),
  ])
  expect(same).toMatchObject({ answer: '200', wrong: false, size: '1.2 kB', took: '10 ms', from: 0, to: 0.1 })
  expect(differs).toMatchObject({ answer: '404, 200', wrong: true, size: '200 B to 1.2 kB', took: '30 ms to 50 ms', from: 0.2, to: 1 })
  expect(cached).toMatchObject({ size: 'Cached' })
  expect(waits).toMatchObject({ answer: 'Waiting, Failed', wrong: true, size: '', took: '10 ms' })
  expect(rowsOf([])).toEqual([])
})

it('adds up what a pane asked for', () => {
  const all = [request(1, by(1), by(2)), request(2, by(1, { size: 300 }))]
  expect([sumOf(all, 1), sumOf(all, 3)]).toEqual([{ requests: 2, size: 1500 }, { requests: 0, size: 0 }])
})
