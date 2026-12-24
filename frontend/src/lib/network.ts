import type { Fetched, Request } from '../../bindings/github.com/risadams/panesthesia/internal/panes'

export const bytes = (size: number) => (size < 1000 ? `${size} B` : size < 999_500 ? `${Number((size / 1000).toPrecision(3))} kB` : `${Number((size / 1e6).toPrecision(3))} MB`)

export const time = (ms: number) => (ms < 1 ? '<1 ms' : ms < 999.5 ? `${Math.round(ms)} ms` : `${(ms / 1000).toFixed(ms < 9950 ? 2 : 1)} s`)

export const wrong = ({ state, status }: Fetched) => state === 'failed' || status >= 400

export const answer = ({ state, status }: Fetched) => (state === 'failed' ? 'Failed' : status ? String(status) : 'Waiting')

/** From the least to the most, or the one that all of them have. */
export function range(all: number[], spell: (one: number) => string): string {
  if (all.length === 0) return ''
  const [least, most] = [spell(Math.min(...all)), spell(Math.max(...all))]
  return least === most ? least : `${least} to ${most}`
}

export interface Row {
  id: number
  name: string
  method: string
  address: string
  kind: string
  /** Every answer it had, such as "200, 404". */
  answer: string
  wrong: boolean
  size: string
  took: string
  /** Where it lies in the time that all of them took, from 0 to 1. */
  from: number
  to: number
  by: Fetched[]
}

export function rowsOf(requests: Request[]): Row[] {
  const end = Math.max(1, ...requests.flatMap(({ by }) => (by ?? []).map(({ began, took }) => began + took)))
  return requests.map(({ id, name, method, address, kind, by }) => {
    const all = by ?? []
    const over = all.filter(({ state }) => state !== 'waiting')
    const sizes = all.filter(({ size }) => size > 0).map(({ size }) => size)
    return {
      id, name, method, address, kind, by: all,
      answer: [...new Set(all.map(answer))].join(', '),
      wrong: all.some(wrong),
      size: sizes.length > 0 ? range(sizes, bytes) : all.some(({ cached }) => cached) ? 'Cached' : '',
      took: range(over.map(({ took }) => took), time),
      from: Math.min(...all.map(({ began }) => began)) / end,
      to: Math.max(...all.map(({ began, took }) => began + took)) / end,
    }
  })
}

/** What one pane asked for in all. */
export function sumOf(requests: Request[], pane: number) {
  const all = requests.flatMap(({ by }) => (by ?? []).filter((one) => one.pane === pane))
  return { requests: all.length, size: all.reduce((sum, { size }) => sum + size, 0) }
}
