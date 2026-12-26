<!-- A page of the browser, as a picture that can be used like the page itself. -->
<script lang="ts">
  import type { Snippet } from 'svelte'
  import type { Ask } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
  import { painter, type Picture } from './frames'
  import { inputQueue, newestOnly, pointerEvent, type PaneEvent } from './input'
  import Picker from './Picker.svelte'
  import Suggestions from './Suggestions.svelte'
  import { takeTyping } from './typing'

  interface Size {
    width: number
    height: number
  }

  interface Props {
    /** How large the page is, in its own pixels. */
    page: Size
    /** How large it is drawn, in the screen's. */
    pixels: Size
    /** How many of those there are for each of the window's. */
    density: number
    label: string
    /** What typing in it is called. */
    typed: string
    /** Asks for its pictures. What it returns stops them. */
    pictures: (show: (picture: Picture) => void) => () => void
    /** Tells Go how large it is drawn, which is nothing while it is out of sight. */
    show: (width: number, height: number, density: number) => Promise<void>
    /** Tells Go what is done in it. */
    input: (events: PaneEvent[]) => Promise<void>
    /** Says that it is being used. */
    use?: () => void
    /** What the page would open outside itself, if anything. */
    ask?: Ask
    /** There is no more need to show that. */
    answered: () => void
    /** The tooltip of what the pointer is on. */
    tip: string
    /** Whether a press picks what is under it, and moving shows what that would be. */
    aiming?: boolean
    /** Says where the pointer is while it does, in the page's pixels, or that it has left. */
    point?: (at: { x: number; y: number; pick: boolean } | undefined) => void
    /** What lies over it. */
    children?: Snippet
  }

  const { page, pixels, density, label, typed, pictures, show, input, use, ask, answered, tip, aiming = false, point, children }: Props = $props()

  const zoom = $derived(pixels.width / density / page.width)

  let canvas: HTMLCanvasElement
  let field: HTMLTextAreaElement
  let inSight = $state(false)
  /** Whether the picture has a pixel for each of the screen's. It is copied as it is then: a length in
   *  CSS is rarely that many pixels exactly, and the browser would blur the picture to make up for it. */
  let whole = $state(false)

  $effect(() => {
    const paint = painter(canvas)
    return pictures((picture) => void paint(picture.data).then(() => (whole = canvas.width === pixels.width && canvas.height === pixels.height)))
  })

  $effect(() => {
    const observer = new IntersectionObserver((entries) => {
      inSight = entries.at(-1)?.isIntersecting ?? false
    })
    observer.observe(canvas)
    return () => observer.disconnect()
  })

  // The browser makes pictures for the size they are drawn, and none for a page out of sight.
  const tell = newestOnly(({ width, height, density }: Size & { density: number }) => show(width, height, density))
  let hidden = $state(document.hidden) // As when the window is minimised.
  $effect(() => {
    tell(inSight && !hidden ? { width: pixels.width, height: pixels.height, density } : { width: 0, height: 0, density })
  })

  const send = inputQueue((events) => input(events))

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
    const passed = pointerEvent(kind, event, canvas, page.width, page.height)
    if (aiming && kind === 'move') return point?.({ x: passed.x ?? 0, y: passed.y ?? 0, pick: false })
    if (kind === 'press' || kind === 'release') passed.clicks = clicks
    send(passed)
  }

  let typing = $state({ x: 0, y: 0 })
  let pressed = { at: 0, x: 0, y: 0, button: -1 }

  // The page hears nothing of a press that picks, nor of its end.
  let picking = false
  function press(event: PointerEvent) {
    event.preventDefault()
    if (event.button > 2) return // The window's own, for back and forward.
    if (ask) answered()
    use?.()
    if (aiming) {
      const { x = 0, y = 0 } = pointerEvent('move', event, canvas, page.width, page.height)
      picking = true
      return point?.({ x, y, pick: true })
    }
    held = true
    // The pointer stays with the page while a button is down, so a drag can leave it and return.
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
    if (picking) return void (picking = held)
    pass('release', event)
  }

  function wheel(event: WheelEvent) {
    event.preventDefault()
    if (ask) answered() // The field is about to be somewhere else.
    pass('wheel', event)
  }
</script>

<svelte:document onvisibilitychange={() => (hidden = document.hidden)} />

<div class="glass">
  <canvas
    bind:this={canvas}
    width="1"
    height="1"
    style:height="{pixels.height / density}px"
    aria-label={label}
    onpointermove={(event) => pass('move', event)}
    onpointerdown={press}
    onpointerup={release}
    onpointercancel={() => (held = false)}
    onpointerleave={() => aiming && point?.(undefined)}
    class:aiming
    class:whole
    title={(!aiming && tip) || undefined}
    onwheel={wheel}
    oncontextmenu={(event) => event.preventDefault()}
  ></canvas>
  <textarea
    bind:this={field}
    data-stop
    data-page
    style:left="{typing.x}px"
    style:top="{typing.y}px"
    aria-label="Typing for {typed}. F6 leaves it."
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
  {@render children?.()}
</div>

<style>
  .glass {
    position: relative;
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

  .aiming {
    cursor: crosshair;
  }

  .whole {
    image-rendering: pixelated;
  }

  canvas {
    display: block;
    width: 100%;
    background: #fff;
    touch-action: none;
  }
</style>
