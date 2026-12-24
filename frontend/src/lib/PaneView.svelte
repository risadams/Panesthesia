<script lang="ts">
  import { devicePixelRatio } from 'svelte/reactivity/window'
  import { Service as Panes, type Ask, type Pane } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
  import { painter, type Picture } from './frames'
  import { inputQueue, newestOnly, pointerEvent, type PaneEvent } from './input'
  import PaneSettings from './PaneSettings.svelte'
  import Picker from './Picker.svelte'
  import Suggestions from './Suggestions.svelte'
  import { takeTyping } from './typing'

  interface Props {
    pane: Pane
    /** How large the pane is drawn: 1 is a CSS pixel of the page for each one of the window. */
    zoom: number
    /** Asks for this pane's pictures. What it returns stops them. */
    pictures: (pane: number, show: (picture: Picture) => void) => () => void
    /** Whether the panes are synced at all. */
    together: boolean
    /** Whether this one is, when they are. */
    synced: boolean
    /** Why the pane didn't do what was done in another, if it didn't. */
    note?: string
    /** Where the pane is, if it isn't where the address says. */
    elsewhere: string
    crashed: boolean
    /** Says that the pane is being used. */
    use: () => void
    /** What the page would open outside itself, if anything. */
    ask?: Ask
    /** There is no more need to show that. */
    answered: () => void
    /** The tooltip of what the pointer is on. */
    tip: string
    /** Asks for the pane to be something else. It is once `pane` says so. */
    change: (wanted: Pane) => Promise<void>
  }

  let { pane, zoom, pictures, together, synced = $bindable(), note, elsewhere, crashed, use, ask, answered, tip, change }: Props = $props()

  const NOTES: Record<string, string> = {
    missing: 'Not found at this size',
    hidden: 'Hidden at this size',
    covered: 'Covered at this size',
    crowded: 'Too close to something else here',
    frame: "Can't follow into this frame",
    busy: 'The other page was too busy',
    asking: 'Waiting for an answer',
    download: "Panes don't keep downloads",
    window: "Panes can't show the window this opens",
  }

  const status = $derived.by(() => {
    if (crashed) return 'This page crashed. Reload to try again'
    if (note) return NOTES[note] ?? 'Not followed here'
    return elsewhere && `At ${elsewhere}`
  })

  let canvas: HTMLCanvasElement
  let field: HTMLTextAreaElement
  let inSight = $state(false)

  $effect(() => {
    const paint = painter(canvas)
    return pictures(pane.id, (picture) => void paint(picture.data))
  })

  $effect(() => {
    const observer = new IntersectionObserver((entries) => {
      inSight = entries.at(-1)?.isIntersecting ?? false
    })
    observer.observe(canvas)
    return () => observer.disconnect()
  })

  // The pane is drawn over a whole number of the screen's own pixels. A picture stretched by even
  // half of one is blurred.
  const density = $derived(devicePixelRatio.current ?? 1)
  const pixels = $derived({ width: Math.round(pane.width * zoom * density), height: Math.round(pane.height * zoom * density) })

  // The browser makes pictures for the size they are drawn, and none for a pane out of sight.
  const show = $derived.by(() => {
    const id = pane.id
    return newestOnly(({ width, height, density }: { width: number; height: number; density: number }) => Panes.Show(id, width, height, density))
  })
  $effect(() => {
    show(inSight ? { ...pixels, density } : { width: 0, height: 0, density })
  })

  const send = $derived.by(() => {
    const id = pane.id
    return inputQueue((events) => Panes.Input(id, events))
  })

  $effect(() => takeTyping(field, type))

  function choose(text: string) {
    send({ kind: 'choose', text })
  }

  function close() {
    if (!ask) return
    answered()
    field.focus({ preventScroll: true })
  }

  // The arrows choose from what a field suggests, and Enter takes it. Everything else is typing.
  let suggested = $state(-1)
  $effect(() => {
    void ask
    suggested = -1
  })
  let taken = ''
  function type(event: PaneEvent) {
    const count = ask?.kind === 'suggestions' ? (ask.options?.length ?? 0) : 0
    if (event.kind === 'keyup' && event.code === taken) {
      taken = ''
      return
    }
    if (event.kind === 'keydown' && count > 0) {
      const step = { ArrowDown: 1, ArrowUp: -1 }[event.key ?? '']
      if (step) suggested = suggested < 0 && step < 0 ? count - 1 : (suggested + step + count) % count
      else if (event.key === 'Enter' && suggested >= 0) take(ask?.options?.[suggested].label ?? '')
      else if (event.key === 'Escape') answered()
      else return send(event)
      taken = event.code ?? ''
      return
    }
    send(event)
  }

  function take(text: string) {
    answered()
    choose(text)
  }

  let held = $state(false)

  let clicks = 1

  function pass(kind: string, event: MouseEvent) {
    const passed = pointerEvent(kind, event, canvas, pane.width, pane.height)
    if (kind === 'press' || kind === 'release') passed.clicks = clicks
    send(passed)
  }

  let typing = $state({ x: 0, y: 0 })
  let pressed = { at: 0, x: 0, y: 0, button: -1 }

  function press(event: PointerEvent) {
    event.preventDefault()
    if (event.button > 2) return // The window's own, for back and forward.
    if (ask) answered()
    use()
    held = true
    // The pointer stays with the pane while a button is down, so a drag can leave it and return.
    canvas.setPointerCapture(event.pointerId)
    // An input method shows its suggestions beside the field, so the field goes where the typing
    // is likely to be.
    typing = { x: event.offsetX, y: event.offsetY }
    field.focus({ preventScroll: true })
    const again =
      event.timeStamp - pressed.at < 500 &&
      event.button === pressed.button &&
      Math.hypot(event.clientX - pressed.x, event.clientY - pressed.y) < 5
    clicks = again ? clicks + 1 : 1
    pressed = { at: event.timeStamp, x: event.clientX, y: event.clientY, button: event.button }
    pass('press', event)
  }

  function release(event: PointerEvent) {
    if (event.button > 2) return
    held = event.buttons !== 0
    pass('release', event)
  }

  function wheel(event: WheelEvent) {
    event.preventDefault()
    if (ask) answered() // The field is about to be somewhere else.
    pass('wheel', event)
  }
</script>

<figure style:width="{pixels.width / density}px">
  <figcaption>
    {pane.width} × {pane.height}
    <PaneSettings {pane} {change} />
    <label><input type="checkbox" bind:checked={synced} disabled={!together} aria-label="Sync the {pane.width} by {pane.height} pane" /> Sync</label>
  </figcaption>
  <div>
    <canvas
      bind:this={canvas}
      width="1"
      height="1"
      style:height="{pixels.height / density}px"
      aria-label="The page at {pane.width} by {pane.height}"
      onpointermove={(event) => pass('move', event)}
      onpointerdown={press}
      onpointerup={release}
      onpointercancel={() => (held = false)}
      title={tip || undefined}
      onwheel={wheel}
      oncontextmenu={(event) => event.preventDefault()}
    ></canvas>
    <textarea
      bind:this={field}
      data-stop
      style:left="{typing.x}px"
      style:top="{typing.y}px"
      aria-label="Typing for the {pane.width} by {pane.height} pane. F6 leaves it."
      autocomplete="off"
      autocapitalize="off"
      spellcheck="false"
    ></textarea>
    {#if ask?.kind === 'suggestions'}
      <Suggestions {ask} {zoom} at={suggested} choose={take} />
    {:else if ask}
      {#key ask}
        <Picker {ask} {zoom} {held} {choose} done={close} />
      {/key}
    {/if}
    <span role="status">{status}</span>
  </div>
</figure>

<style>
  figure {
    flex: none;
    margin: 0;
  }

  figcaption {
    position: relative;
    display: flex;
    gap: 0.75rem;
    white-space: nowrap;
    padding-block: 0.25rem;
    font-size: 0.8125rem;
    /* A whole number of pixels, so that the canvas below starts on one. Text drawn across two
       half pixels is blurred. */
    line-height: 1.25rem;
  }

  /* It lies over the picture, because a narrow pane has no room above it and a line of its own
     would move the picture. */
  span {
    position: absolute;
    inset-block-end: 0;
    inset-inline-start: 0;
    max-width: 100%;
    overflow-wrap: anywhere;
    background: Canvas;
    color: CanvasText;
    font-size: 0.8125rem;
    pointer-events: none;
  }

  span:not(:empty) {
    padding: 0.125rem 0.5rem;
  }

  figcaption input {
    margin: 0;
    vertical-align: middle;
  }

  div {
    position: relative;
  }

  div:focus-within {
    outline: 2px solid Highlight;
    outline-offset: 2px;
  }

  /* Takes the typing, and is never seen: what is typed shows in the picture. */
  textarea {
    position: absolute;
    width: 1px;
    height: 1em;
    padding: 0;
    border: 0;
    opacity: 0;
    resize: none;
    overflow: hidden;
    pointer-events: none;
  }

  canvas {
    display: block;
    width: 100%;
    background: #fff;
    touch-action: none;
  }
</style>
