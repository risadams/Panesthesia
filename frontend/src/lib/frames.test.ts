import { describe, expect, it } from 'vitest'
import { unpack } from './frames'

describe('unpack', () => {
  it('takes apart every picture in an answer', () => {
    const answer = new Uint8Array([2, 0, 0, 0, 1, 1, 0, 0, 3, 0, 0, 0, 7, 8, 9, 5, 0, 0, 0, 2, 1, 0, 0, 1, 0, 0, 0, 4])
    expect(unpack(answer.buffer).map(({ pane, number, jpeg }) => [pane, number, [...jpeg]])).toEqual([
      [2, 257, [7, 8, 9]],
      [5, 258, [4]],
    ])
  })

  it('finds nothing in an empty answer', () => {
    expect(unpack(new ArrayBuffer(0))).toEqual([])
  })
})
