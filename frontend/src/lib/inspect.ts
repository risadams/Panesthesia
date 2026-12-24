import type { Shape } from '../../bindings/github.com/risadams/panesthesia/internal/panes'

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
