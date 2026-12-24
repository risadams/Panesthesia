import { expect, it } from 'vitest'
import type { Changed, Ruled, Shape } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
import { cssOf, differences, overruled, telling } from './inspect'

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

it('knows which lines another has more say than', () => {
  const rule = (...lines: [string, string, string?][]) => ({ declarations: lines.map(([name, value, how]) => ({ name, value, off: how === 'off', wrong: how === 'wrong' })) }) as Ruled
  const rules = [
    rule(['color', 'red'], ['color', 'blue'], ['margin', '1px', 'off'], ['gap', 'many', 'wrong']),
    rule(['color', 'green !important'], ['margin', '2px'], ['gap', '2px']),
    rule(['color', 'pink !important'], ['margin', '3px']),
  ]
  expect([...overruled(rules)].sort()).toEqual(['0 0', '0 1', '2 0', '2 1'])
})

it('writes what was changed as CSS', () => {
  const change = (part: Partial<Changed>) => ({ id: 1, file: 'shop.css', line: 4, around: [], selector: '.shelf', now: [], gone: [], missing: [], ...part }) as Changed
  expect(
    cssOf([
      change({ now: ['color: blue'], gone: ['color: red', 'margin: 4px'] }),
      change({ file: 'a script', line: 0, around: ['@supports (gap: 1px)', '@media (min-width: 640px)'], now: ['gap: 3px'] }),
    ]),
  ).toBe(`/* shop.css, line 4 */
.shelf {
  color: blue;
  /* without margin: 4px; */
}

/* a script */
@supports (gap: 1px) {
  @media (min-width: 640px) {
    .shelf {
      gap: 3px;
    }
  }
}`)
})
