import { expect, test } from 'vitest'
import { understand } from './left'

const fresh = { row: false, free: false, zoom: undefined, focus: undefined, alone: [], together: true, lists: false, bench: undefined }

test('a window is as it was left', () => {
  const left = { row: true, free: true, zoom: 0.5, focus: 2, alone: [0, 1], together: false, lists: true, bench: 'Network' as const }
  expect(understand(JSON.stringify(left), 3)).toEqual(left)
})

test('what makes no sense is as in a new window', () => {
  for (const text of [null, '', '{', 'null', '3', '[]', '"row"', '{"row":1,"free":"yes","zoom":"0.5","focus":-1,"alone":3,"bench":"Kitchen"}', '{"zoom":900,"focus":1.5,"alone":["0"]}']) expect(understand(text, 3), text ?? 'nothing').toEqual(fresh)
})

test('a pane that is no longer there is left out', () => {
  expect(understand('{"focus":2,"alone":[0,2]}', 2)).toEqual({ ...fresh, alone: [0] })
})
