import type { Event as PaneEvent } from '../../bindings/github.com/risadams/panesthesia/internal/panes'

export type { PaneEvent }

/**
 * Sends what is done in one pane, in order and one batch at a time. Two calls to Go at once could
 * arrive the wrong way round, and release a button before it was pressed. The pointer and the keys
 * share a queue for the same reason: a field has to be pressed before it is typed in. While a
 * batch is on its way, moves are merged into the newest and scrolling is added up.
 */
export function inputQueue(send: (events: PaneEvent[]) => Promise<void>): (event: PaneEvent) => void {
  let waiting: PaneEvent[] = []
  let sending = false

  async function drain() {
    sending = true
    while (waiting.length > 0) {
      const batch = waiting
      waiting = []
      // A pane that has gone takes no more events, and says so wherever it matters.
      await send(batch).catch(() => undefined)
    }
    sending = false
  }

  return (event) => {
    const last = waiting.at(-1)
    if (last?.kind === event.kind && event.kind === 'move') {
      waiting[waiting.length - 1] = event
    } else if (last?.kind === event.kind && event.kind === 'wheel') {
      waiting[waiting.length - 1] = {
        ...event,
        deltaX: (last.deltaX ?? 0) + (event.deltaX ?? 0),
        deltaY: (last.deltaY ?? 0) + (event.deltaY ?? 0),
      }
    } else {
      waiting.push(event)
    }
    if (!sending) void drain()
  }
}

/** Calls `act` with the newest value given, one call at a time, and skips values it missed. */
export function newestOnly<T>(act: (value: T) => Promise<void>): (value: T) => void {
  let next: { value: T } | undefined
  let busy = false
  return (value) => {
    next = { value }
    if (busy) return
    busy = true
    void (async () => {
      while (next) {
        const { value } = next
        next = undefined
        await act(value).catch(() => undefined)
      }
      busy = false
    })()
  }
}

const BUTTONS = ['left', 'middle', 'right']

/** The keys held down during an event, as Go wants them. */
export function keysHeld(event: MouseEvent | KeyboardEvent): number {
  return (event.altKey ? 1 : 0) + (event.ctrlKey ? 2 : 0) + (event.metaKey ? 4 : 0) + (event.shiftKey ? 8 : 0)
}

/** Puts a pointer's DOM event into the pane's own terms. The canvas may be drawn at any size. */
export function pointerEvent(kind: string, event: MouseEvent, canvas: HTMLElement, width: number, height: number): PaneEvent {
  const box = canvas.getBoundingClientRect()
  const result: PaneEvent = {
    kind,
    x: ((event.clientX - box.left) / box.width) * width,
    y: ((event.clientY - box.top) / box.height) * height,
    held: event.buttons,
    keys: keysHeld(event),
  }
  if (kind === 'press' || kind === 'release') {
    result.button = BUTTONS[event.button] ?? 'none'
    result.clicks = 1
  }
  if (event instanceof WheelEvent) {
    // Some systems count in lines instead of pixels.
    const unit = event.deltaMode === WheelEvent.DOM_DELTA_LINE ? 16 : 1
    result.deltaX = event.deltaX * unit
    result.deltaY = event.deltaY * unit
  }
  return result
}
