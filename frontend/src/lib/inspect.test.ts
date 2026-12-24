import { expect, it } from 'vitest'
import type { Shape } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
import { differences, telling } from './inspect'

const shape = (pane: number, styles: Record<string, string>, problem = '') =>
  ({ pane, problem, styles: Object.entries(styles).map(([name, value]) => ({ name, value })) }) as Shape

it('says which panes have which value, where they differ', () => {
  const phone = { width: '350px', 'font-size': '16px', color: 'red', gap: 'normal' }
  expect(differences([shape(1, phone), shape(2, phone), shape(3, {}, 'hidden'), shape(4, { ...phone, width: '500px', 'font-size': '20px' })])).toEqual([
    { name: 'font-size', values: [{ value: '16px', panes: [1, 2] }, { value: '20px', panes: [4] }] },
  ])
  expect(differences([shape(1, phone)])).toEqual([])
  expect(differences([])).toEqual([])
})

it('leaves out what most elements are', () => {
  const styles = { display: 'block', position: 'static', top: 'auto', margin: '0px 10px', 'line-height': 'normal', border: '0px none rgb(0, 0, 0)', opacity: '1' }
  expect(telling(shape(1, styles)).map(({ name }) => name)).toEqual(['display', 'margin'])
})
