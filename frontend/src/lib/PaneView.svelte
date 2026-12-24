<script lang="ts">
  import { devicePixelRatio } from 'svelte/reactivity/window'
  import { Service as Panes, type Ask, type Pane, type Shape, type Turn } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
  import { painter, type Picture } from './frames'
  import { across, ROOMY } from './layout'
  import { inputQueue, newestOnly, pointerEvent, type PaneEvent } from './input'
  import { nameOf } from './devices'
  import Icon from './Icon.svelte'
  import PaneSettings from './PaneSettings.svelte'
  import Outline from './Outline.svelte'
  import Picker from './Picker.svelte'
  import Ruler from './Ruler.svelte'
  import Suggestions from './Suggestions.svelte'
  import { takeTyping } from './typing'

  interface Props {
    pane: Pane
    /** How large the pane is drawn: 1 is a CSS pixel of the page for each one of the window. */
    zoom: number
    /** How wide the canvas takes the pane to be, which stays as it was while its ruler is dragged. */
    lies: number
    /** Where the site that is open changes. */
    turns: Turn[]
    resize: (width: number) => void
    /** Makes it this much wider than it is, or is about to be. */
    widen: (by: number) => void
    /** Says when its ruler is taken hold of, and when it is let go of. */
    hold: (on: boolean) => void
    /** Adds a pane of a width. */
    add: (width: number) => void
    /** Looks again at where the site changes. */
    look: () => void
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
    /** How wide the page is, if it scrolls sideways. */
    wide: number
    /** Whether it is the one that was used last. */
    picked: boolean
    /** Says that the pane is being used. */
    use: () => void
    /** What the page would open outside itself, if anything. */
    ask?: Ask
    /** There is no more need to show that. */
    answered: () => void
    /** The tooltip of what the pointer is on. */
    tip: string
    /** Asks for the pane to be something else. It is once `pane` says so. */
    change: (part: Partial<Pane>) => Promise<void>
    /** Whether a press picks what is under it, and moving shows what that would be. */
    aiming: boolean
    /** Says where the pointer is while it does, in the pane's pixels, or that it has left. */
    point: (at: { x: number; y: number; pick: boolean } | undefined) => void
    /** What the pointer is on, and what that is called if it is in this pane. */
    pointed?: Shape
    pointedName?: string
    /** What is picked, as it is here. */
    shape?: Shape
    /** Whether it has the canvas to itself. */
    alone: boolean
    focus: () => void
    remove: () => void
  }

  let { pane, zoom, lies, turns, resize, widen, hold, add, look, pictures, together, synced = $bindable(), note, elsewhere, crashed, wide, picked, use, ask, answered, tip, change, aiming, point, pointed, pointedName, shape, alone, focus, remove }: Props = $props()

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
  const name = $derived(nameOf(pane))
  const pixels = $derived({ width: Math.round(pane.width * zoom * density), height: Math.round(pane.height * zoom * density) })
  const room = $derived(Math.max(across({ ...pane, width: lies }, zoom), Math.round(lies * zoom * density) / density))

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
    if (aiming && kind === 'move') return point({ x: passed.x ?? 0, y: passed.y ?? 0, pick: false })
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
    use()
    if (aiming) {
      const { x = 0, y = 0 } = pointerEvent('move', event, canvas, pane.width, pane.height)
      picking = true
      return point({ x, y, pick: true })
    }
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
    if (picking) return void (picking = held)
    pass('release', event)
  }

  function wheel(event: WheelEvent) {
    event.preventDefault()
    if (ask) answered() // The field is about to be somewhere else.
    pass('wheel', event)
  }
</script>

<figure id="pane-{pane.id}" class:alone class:picked class:crashed class:wide={wide > 0} class:held={lies !== pane.width} class:tight={room < ROOMY} style:width={alone ? undefined : `${room}px`}>
  {#if !alone}
    <figcaption>
      <strong title={name}>{name}</strong>
      {#if !name.startsWith(String(pane.width))}<span class="number">{pane.width}</span>{/if}
      <span class="tools">
        {#if pixels.width / density >= 240}
          <button
            class="icon small"
            aria-label="Dark page in the {pane.width} by {pane.height} pane"
            title="Ask the page for its dark colours"
            aria-pressed={pane.scheme === 'dark'}
            onclick={() => change({ scheme: pane.scheme === 'dark' ? '' : 'dark' })}><Icon name="night" size={14} /></button
          >
        {/if}
        <PaneSettings {pane} {change} {together} bind:synced />
        <button class="icon small" aria-label="Focus on the {pane.width} by {pane.height} pane" title="Focus" onclick={focus}><Icon name="focus" size={14} /></button>
        <button class="icon small" aria-label="Remove the {pane.width} by {pane.height} pane" title="Remove" onclick={remove}><Icon name="close" size={14} /></button>
      </span>
    </figcaption>
  {/if}
  <div class="frame" style:width="{pixels.width / density}px">
    {#if !alone}
      <Ruler
        {pane}
        scale={pixels.width / density / pane.width}
        {turns}
        {resize}
        {widen}
        hold={(on) => {
          if (on) use()
          hold(on)
        }}
        {add}
        {look}
      />
    {/if}
    <div class="glass">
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
        onpointerleave={() => aiming && point(undefined)}
        class:aiming
        title={(!aiming && tip) || undefined}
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
      {#if shape || pointed}
        <div class="over">
          {#if shape && !shape.problem}<Outline {shape} scale={pixels.width / density / pane.width} />{/if}
          {#if pointed && !pointed.problem}<Outline shape={pointed} scale={pixels.width / density / pane.width} name={pointedName} parts />{/if}
        </div>
      {/if}
      <span class="status" role="status">{status}</span>
    </div>
  </div>
  {#if wide > 0 && !alone}<p class="note" title="The page is {wide} wide">Scrolls sideways</p>{/if}
</figure>

<style>
  /* The canvas has to start on a whole pixel, or its text is blurred. So nothing here is as large
     as its text happens to be: lib/layout.ts says how large each part is. */
  figure {
    position: relative;
    isolation: isolate;
    flex: none;
    margin: 0;
  }

  /* Its settings lie over the panes after it. So does the pane itself, while it is made wider. */
  figure:has(:global(details[open])),
  .held {
    z-index: 5;
  }

  figcaption {
    position: relative;
    display: flex;
    align-items: center;
    gap: 6px;
    height: 24px;
    margin-block-end: 4px;
    white-space: nowrap;
  }

  strong {
    overflow: hidden;
    font-size: 16px;
    font-weight: 500;
    text-overflow: ellipsis;
  }

  .tools {
    display: flex;
    margin-inline-start: auto;
  }

  /* A narrow pane's buttons lie over its name, and only while they are wanted. */
  .tight .tools {
    position: absolute;
    inset-inline-end: 0;
    background: var(--paper);
    box-shadow: -8px 0 8px var(--paper);
  }

  .tight:not(.picked) figcaption:not(:hover, :focus-within, :has(:global(details[open]))) .tools {
    opacity: 0;
  }

  .tools [aria-pressed='true'] {
    background: var(--ink);
    color: var(--paper);
  }

  /* It lies over the picture, because a narrow pane has no room above it and a line of its own
     would move the picture. */
  .status {
    position: absolute;
    inset-block-end: 0;
    inset-inline-start: 0;
    max-width: 100%;
    box-sizing: border-box;
    overflow-wrap: anywhere;
    background: var(--paper);
    color: var(--ink);
    pointer-events: none;
  }

  .status:not(:empty) {
    padding: 2px 8px;
  }

  .frame,
  .glass {
    position: relative;
  }

  .frame {
    outline: 1px solid var(--edge);
  }

  .alone .frame {
    outline: 0;
  }

  /* The ink that runs out of the pane that is used. */
  .picked:not(.alone) .frame::before {
    position: absolute;
    z-index: -1;
    inset: -28px -24px -20px;
    background:
      radial-gradient(closest-side at 46% 48%, var(--rose) 82%, transparent),
      radial-gradient(closest-side at 55% 53%, var(--rose) 82%, transparent);
    opacity: 0.2;
    content: '';
    pointer-events: none;
  }

  .picked:not(.alone) .frame,
  .frame:has(.glass:focus-within) {
    outline: 3px solid var(--rose);
  }

  .alone .frame:has(.glass:focus-within) {
    outline: 0;
  }

  .crashed .frame,
  .wide:not(.alone) .frame,
  .wide:not(.alone) .frame:has(.glass:focus-within) {
    outline: 3px dashed var(--wrong);
  }

  /* In the room there is below every pane (BELOW, in lib/layout.ts). */
  .note {
    position: absolute;
    inset-block-start: 100%;
    color: var(--wrong);
    font-size: 14px;
    font-weight: 500;
    line-height: 20px;
    white-space: nowrap;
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

  .over {
    position: absolute;
    inset: 0;
    overflow: hidden;
    pointer-events: none;
  }

  .aiming {
    cursor: crosshair;
  }

  canvas {
    display: block;
    width: 100%;
    background: #fff;
    touch-action: none;
  }
</style>
