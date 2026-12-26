import type { Changed, Ruled, Shape } from '../../bindings/github.com/risadams/panesthesia/internal/panes'

/** What an element can be held as, by what Go calls it. */
export const POSES: Record<string, string> = { hover: 'Hovered', focus: 'Focused', 'focus-visible': 'Focused by key', active: 'Pressed', visited: 'Visited' }

/** A property that isn't the same in every pane, and which panes have which value. */
export interface Difference {
  name: string
  values: { value: string; panes: number[] }[]
}

// Its size has a place of its own, and is seldom the same anywhere.
const SIZE = ['width', 'height']

export function differences(shapes: Shape[]): Difference[] {
  const there = shapes.filter(({ problem }) => !problem)
  const names = new Set(there.flatMap(({ styles }) => (styles ?? []).map(({ name }) => name)))
  return [...names]
    .filter((name) => !SIZE.includes(name))
    .map((name) => {
      const values: Difference['values'] = []
      for (const { pane, styles } of there) {
        const value = styles?.find((style) => style.name === name)?.value ?? ''
        const same = values.find((one) => one.value === value)
        if (same) same.panes.push(pane)
        else values.push({ value, panes: [pane] })
      }
      return { name, values }
    })
    .filter(({ values }) => values.length > 1)
}

// What most elements are, which isn't worth a line.
const USUAL: Record<string, string> = {
  position: 'static', 'z-index': 'auto', 'min-width': '0px', 'max-width': 'none', 'min-height': '0px', 'max-height': 'none', margin: '0px', padding: '0px',
  overflow: 'visible', float: 'none', 'flex-direction': 'row', 'flex-wrap': 'nowrap', flex: '0 1 auto', order: '0', 'grid-template-columns': 'none',
  'grid-template-rows': 'none', columns: 'auto', 'font-style': 'normal', 'letter-spacing': 'normal', 'text-align': 'start', 'text-transform': 'none',
  'text-decoration-line': 'none', 'white-space': 'normal', 'background-color': 'rgba(0, 0, 0, 0)', 'background-image': 'none', 'border-radius': '0px',
  'box-shadow': 'none', opacity: '1', visibility: 'visible', filter: 'none', transform: 'none', 'object-fit': 'fill',
}
const NOTHING = ['auto', 'normal']

export const telling = ({ styles }: Shape) =>
  (styles ?? []).filter(({ name, value }) => value !== (USUAL[name] ?? '') && !(NOTHING.includes(value) && !USUAL[name]) && !(name === 'border' && value.startsWith('0px')))

/**
 * The lines that another has more say than, as "rule line". The rules come with the strongest
 * first, but for what is important. Only the same property is compared, and not a shorthand.
 */
export function overruled(rules: Ruled[]): Set<string> {
  const over = new Set<string>()
  const winners = new Map<string, { at: string; important: boolean }>()
  rules.forEach(({ declarations }, rule) => {
    const lines = (declarations ?? []).map((one, line) => ({ ...one, at: `${rule} ${line}` }))
    for (const { name, value, off, wrong, at } of lines.reverse()) {
      if (off || wrong) continue
      const important = value.endsWith('!important')
      const winner = winners.get(name)
      if (winner && (winner.important || !important)) over.add(at)
      else {
        if (winner) over.add(winner.at)
        winners.set(name, { at, important })
      }
    }
  })
  return over
}

/** How many there are, in words. */
export function countOf(changes: Changed[]): string {
  const what = changes.some(({ kind }) => kind === 'words') ? 'change' : 'rule'
  return `${changes.length} ${what}${changes.length === 1 ? '' : 's'}${what === 'rule' ? ' changed' : ''}`
}

/** What was changed, as it would be written in the site's files. */
export function cssOf(changes: Changed[]): string {
  return changes
    .map(({ kind, file, line, around, selector, now, gone, from, to }) => {
      // Words go in the page and not in its CSS, so they are only told.
      const plain = (text = '') => text.replaceAll('*/', '* /')
      if (kind === 'words') return `/* ${plain(selector)} says "${plain(to)}", and not "${plain(from)}" */`
      const nameOf = (text: string) => text.slice(0, text.indexOf(':'))
      const left = (gone ?? []).filter((text) => !now?.some((one) => nameOf(one) === nameOf(text)))
      const lines = [...(now ?? []).map((text) => `${text};`), ...left.map((text) => `/* without ${text}; */`)]
      const outer = around ?? []
      const pad = (depth: number, text: string) => '  '.repeat(depth) + text
      return [
        kind === 'own' ? '/* new */' : `/* ${file}${line ? `, line ${line}` : ''} */`,
        ...outer.map((part, i) => pad(i, `${part} {`)),
        pad(outer.length, `${selector} {`),
        ...lines.map((text) => pad(outer.length + 1, text)),
        pad(outer.length, '}'),
        ...outer.map((_, i) => pad(outer.length - 1 - i, '}')),
      ].join('\n')
    })
    .join('\n\n')
}
