import { describe, expect, it } from 'vitest'
import { shortcut } from './shortcuts'

const key = (name: string, held = '') =>
  ({ key: name, altKey: held.includes('a'), ctrlKey: held.includes('c'), metaKey: held.includes('m'), shiftKey: held.includes('s') }) as KeyboardEvent

describe('shortcut', () => {
  it('knows the keys of a browser on Windows and Linux', () => {
    const is = (name: string, held?: string) => shortcut(key(name, held), false, true)
    expect([is('F6'), is('F6', 's'), is('F5'), is('F5', 'c'), is('r', 'c'), is('R', 'cs'), is('l', 'c'), is('ArrowLeft', 'a'), is('ArrowRight', 'a'), is('F4', 'a')]).toEqual([
      'parts', 'parts', 'reload', 'fresh', 'reload', 'fresh', 'address', 'back', 'forward', 'system',
    ])
    // These are the page's. Control and Alt together type a character on many keyboards.
    expect([is('r'), is('l', 'ca'), is('ArrowLeft'), is('ArrowLeft', 'c'), is('[', 'm'), is('F4')]).toEqual(Array(6).fill(undefined))
  })

  it('knows those of a Mac', () => {
    const is = (name: string, held?: string) => shortcut(key(name, held), true, true)
    expect([is('r', 'm'), is('R', 'ms'), is('l', 'm'), is('[', 'm'), is(']', 'm'), is('q', 'm')]).toEqual(['reload', 'fresh', 'address', 'back', 'forward', 'system'])
    expect([is('ArrowLeft', 'a'), is('r', 'c'), is('c', 'm')]).toEqual([undefined, undefined, undefined])
  })

  it('picks an element with the keys that a browser has for it', () => {
    expect([shortcut(key('C', 'cs'), false, true), shortcut(key('C', 'ms'), true, true)]).toEqual(['inspect', 'inspect'])
    expect([shortcut(key('c', 'c'), false, true), shortcut(key('c', 'm'), true, true)]).toEqual([undefined, undefined])
  })

  it('brings back what was removed with the keys that a browser has for it', () => {
    expect([shortcut(key('T', 'cs'), false, true), shortcut(key('T', 'ms'), true, true)]).toEqual(['restore', 'restore'])
  })

  it('opens a tab and turns to another with the keys that a browser has for it', () => {
    expect([shortcut(key('t', 'c'), false, true), shortcut(key('t', 'm'), true, true)]).toEqual(['tab', 'tab'])
    for (const mac of [false, true]) expect([shortcut(key('Tab', 'c'), mac, true), shortcut(key('Tab', 'cs'), mac, true), shortcut(key('Tab'), mac, true)]).toEqual(['next', 'previous', undefined])
  })

  it('makes the app larger and smaller with the keys that a browser has for it', () => {
    for (const [mac, held] of [[false, 'c'], [true, 'm']] as const) expect([shortcut(key('=', held), mac, true), shortcut(key('+', `${held}s`), mac, true), shortcut(key('-', held), mac, true), shortcut(key('0', held), mac, true), shortcut(key('-'), mac, true)]).toEqual(['larger', 'larger', 'smaller', 'usual', undefined])
  })

  it('hides the tools wherever the keys go, and leaves hiding the app to a Mac', () => {
    expect([shortcut(key('H', 'cs'), false, true), shortcut(key('H', 'ms'), true, true)]).toEqual(['tools', 'tools'])
    expect([shortcut(key('h', 'c'), false, true), shortcut(key('h', 'm'), true, true)]).toEqual([undefined, 'system'])
  })

  it('opens the options with a comma, but for a page that is typed in', () => {
    expect([shortcut(key(',', 'c'), false, false), shortcut(key(',', 'm'), true, false)]).toEqual(['options', 'options'])
    expect([shortcut(key(',', 'c'), false, true), shortcut(key(','), false, false)]).toEqual([undefined, undefined])
  })

  it('leaves Control and K to a page that is typed in, and has another key that always finds a tool', () => {
    for (const [mac, held] of [[false, 'c'], [true, 'm']] as const) {
      expect([shortcut(key('k', held), mac, false), shortcut(key('k', held), mac, true)]).toEqual(['find', undefined])
      expect([shortcut(key('P', `${held}s`), mac, false), shortcut(key('P', `${held}s`), mac, true)]).toEqual(['find', 'find'])
      expect([shortcut(key('p', held), mac, false), shortcut(key('K', `${held}s`), mac, false)]).toEqual([undefined, undefined])
    }
  })
})
