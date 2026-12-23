import { describe, expect, it } from 'vitest'
import { newestOnly, pointerQueue, type PaneEvent } from './pointer'

const move = (x: number): PaneEvent => ({ kind: 'move', x, y: 0 })
const wheel = (deltaY: number): PaneEvent => ({ kind: 'wheel', x: 0, y: 0, deltaY })

/** A call to Go that only finishes when the test says so. */
function held<T>() {
  const calls: T[] = []
  const finish: ((ok: boolean) => void)[] = []
  const act = (value: T) =>
    new Promise<void>((done, fail) => {
      calls.push(value)
      finish.push((ok) => (ok ? done() : fail(new Error('gone'))))
    })
  return { calls, act, finish: async (ok = true) => (finish.shift()?.(ok), await new Promise((done) => setTimeout(done))) }
}

describe('pointerQueue', () => {
  it('sends one batch at a time, in order, with moves and scrolling merged', async () => {
    const go = held<PaneEvent[]>()
    const point = pointerQueue(go.act)
    for (const event of [move(1), move(2), move(3), { kind: 'press', x: 3, y: 0 }, wheel(10), wheel(20), move(4)]) point(event)
    expect(go.calls).toEqual([[move(1)]])

    await go.finish()
    expect(go.calls[1]).toMatchObject([move(3), { kind: 'press' }, wheel(30), move(4)])
  })

  it('goes on after a call that fails', async () => {
    const go = held<PaneEvent[]>()
    const point = pointerQueue(go.act)
    point(move(1))
    point(move(2))
    await go.finish(false)
    expect(go.calls).toEqual([[move(1)], [move(2)]])
  })
})

describe('newestOnly', () => {
  it('skips the values it missed while it was busy', async () => {
    const go = held<number>()
    const show = newestOnly(go.act)
    for (const value of [1, 2, 3]) show(value)
    await go.finish()
    expect(go.calls).toEqual([1, 3])
  })
})
