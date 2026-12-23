import type { PaneEvent } from './input'
import { keysHeld } from './input'

/** Shortcuts that belong to the window, wherever the typing goes. */
function isTheWindows(event: KeyboardEvent, mac: boolean): boolean {
  if (event.key === 'F6') return true // Moves between the panes and the address (App.svelte).
  if (mac) return event.metaKey && !event.ctrlKey && ['q', 'w', 'h', 'm', '`'].includes(event.key.toLowerCase())
  return event.altKey && event.key === 'F4'
}

function isPaste(event: KeyboardEvent, mac: boolean): boolean {
  if (event.key.toLowerCase() === 'v') return !event.altKey && (mac ? event.metaKey : event.ctrlKey)
  return !mac && event.key === 'Insert' && event.shiftKey && !event.ctrlKey
}

/** What a key types, if anything. */
function typed(event: KeyboardEvent, mac: boolean, altGraph: boolean): string {
  if (event.key === 'Enter') return '\r'
  if ([...event.key].length !== 1) return '' // "Shift", "ArrowLeft" and the like.
  if (altGraph) return event.key
  if (event.ctrlKey || event.metaKey) return ''
  // Option types a character on macOS. Alt elsewhere is only ever part of a shortcut.
  return event.altKey && !mac ? '' : event.key
}

/**
 * Sends what is typed into a field on to a pane. The field is there because an input method needs
 * one to compose in, and because only a field is given what is pasted. It is always left empty.
 *
 * Returns what stops it.
 */
export function takeTyping(field: HTMLTextAreaElement, send: (event: PaneEvent) => void, mac = navigator.platform.startsWith('Mac')): () => void {
  const held = new Map<string, PaneEvent>()

  function release() {
    for (const event of held.values()) send(event)
    held.clear()
  }

  function keydown(event: KeyboardEvent) {
    // An input method is using the key, or an accent is waiting for its letter. The field gets it,
    // and what comes of it arrives as text.
    if (event.isComposing || event.keyCode === 229 || event.key === 'Dead') return
    if (isTheWindows(event, mac)) return
    // The field has to see this one, or no paste event follows.
    if (isPaste(event, mac)) return
    event.preventDefault()
    const altGraph = event.getModifierState('AltGraph')
    const key: PaneEvent = {
      kind: 'keydown',
      key: event.key,
      code: event.code,
      keyCode: event.keyCode,
      location: event.location,
      // AltGr is reported as Control and Alt on Windows, which would make a shortcut of it.
      keys: altGraph ? keysHeld(event) & ~3 : keysHeld(event),
    }
    held.set(event.code, { ...key, kind: 'keyup' })
    const text = typed(event, mac, altGraph)
    if (text) key.text = text
    if (event.repeat) key.repeat = true
    send(key)
  }

  function keyup(event: KeyboardEvent) {
    const down = held.get(event.code)
    if (!down) return
    event.preventDefault()
    // macOS never says that a key was let go while Command was down.
    if (event.key === 'Meta') return release()
    held.delete(event.code)
    send({ ...down, keys: keysHeld(event) })
  }

  function compositionupdate(event: CompositionEvent) {
    send({ kind: 'compose', text: event.data })
  }

  function compositionend(event: CompositionEvent) {
    // Finished text takes the place of what was being composed. None means that it was given up.
    send(event.data ? { kind: 'text', text: event.data } : { kind: 'compose', text: '' })
    field.value = ''
  }

  // Text from an emoji panel or dictation comes with no key at all.
  function input(event: Event) {
    const { data, inputType, isComposing } = event as InputEvent
    if (isComposing || inputType.includes('Composition')) return
    if (data) send({ kind: 'text', text: data })
    field.value = ''
  }

  function paste(event: ClipboardEvent) {
    event.preventDefault()
    const text = event.clipboardData?.getData('text/plain')
    if (text) send({ kind: 'paste', text })
  }

  const listeners = { keydown, keyup, compositionupdate, compositionend, input, paste, blur: release }
  for (const [kind, listener] of Object.entries(listeners)) field.addEventListener(kind, listener as EventListener)
  return () => {
    release()
    for (const [kind, listener] of Object.entries(listeners)) field.removeEventListener(kind, listener as EventListener)
  }
}
