<script lang="ts">
  import { Service as Panes, type Ask, type Keyboard, type Pane, type Marks as MarksOf, type Note, type Scrolled, type Shape, type Turn } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
  import type { Picture } from './frames'
  import { across, EDGE, ROOMY, type Spot } from './layout'
  import { nameOf } from './devices'
  import Glass from './Glass.svelte'
  import Icon from './Icon.svelte'
  import Marks from './Marks.svelte'
  import Outline from './Outline.svelte'
  import type { Laid } from './overlay'
  import Overlay from './Overlay.svelte'
  import { siteOf } from './own'
  import { density as screenDensity } from './size.svelte'
  import Ruler from './Ruler.svelte'
  import Veil from './Veil.svelte'
  import Taken from './Taken.svelte'

  interface Props {
    pane: Pane
    /** Where it lies in the canvas, if it can be put anywhere. */
    at?: Spot
    /** Moves it that far from where it was taken hold of. */
    put: (by: Spot, how: 'drag' | 'drop' | 'key') => void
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
    /** Whether its settings are open, and what opens or closes them. */
    setting: boolean
    settings: () => void
    /** Why the pane didn't do what was done in another, if it didn't. */
    note?: Note
    /** Where the pane is, if it isn't where the address says. */
    elsewhere: string
    crashed: boolean
    /** Loads its page again, and no other pane's. */
    revive: () => void
    /** How many errors its page has had, and what shows them. */
    errors: number
    hear: () => void
    /** How wide the page is, if it scrolls sideways. */
    wide: number
    /** What has come up for a field, if anything has. */
    keyboard?: Keyboard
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
    /** What is marked here, if anything is. */
    marks?: MarksOf
    /** What is drawn between the page and whoever looks, and how strong it is, from 0 to 1. */
    sight?: { kind: string; strength: number }
    /** What the window lays over it to compare it with, and how far down its page it is. */
    laid?: Laid
    scrolled?: Scrolled
    /** Whether it has the canvas to itself. */
    alone: boolean
    focus: () => void
    remove: () => void
  }

  const { pane, at, put, zoom, lies, turns, resize, widen, hold, add, look, pictures, setting, settings, note, elsewhere, crashed, revive, errors, hear, wide, keyboard, picked, use, ask, answered, tip, change, aiming, point, pointed, pointedName, shape, marks, sight, laid, scrolled, alone, focus, remove }: Props = $props()

  const NOTES: Record<string, string> = {
    missing: 'Not found at this size',
    hidden: 'Hidden at this size',
    covered: 'Covered at this size',
    crowded: 'Too close to something else here',
    frame: "Can't follow into this frame",
    busy: 'The other page was too busy',
    asking: 'Waiting for an answer',
    undropped: 'Nothing here takes a dropped file',
    picker: "Panes don't open or save files this way",
    window: "Panes can't show the window this opens",
  }

  const status = $derived.by(() => {
    if (crashed) return '' // It says so by itself.
    if (note?.problem === 'download') return `Not downloaded: ${note.name || 'a file'}`
    if (note?.problem) return NOTES[note.problem] ?? 'Not followed here'
    return elsewhere && `At ${elsewhere}`
  })

  // The pane is drawn over a whole number of the screen's own pixels. A picture stretched by even
  // half of one is blurred.
  const density = $derived(screenDensity())
  const name = $derived(nameOf(pane))
  const pixels = $derived({ width: Math.round(pane.width * zoom * density), height: Math.round(pane.height * zoom * density) })
  // A page that makes room for a keyboard is less high meanwhile.
  const above = $derived(pane.height - (keyboard?.room ? keyboard.height : 0))
  const page = $derived({ width: pane.width, height: above })
  const drawn = $derived({ width: pixels.width, height: Math.round(above * zoom * density) })
  const room = $derived(Math.max(across({ ...pane, width: lies }, zoom), Math.round(lies * zoom * density) / density))

  // Its caption is what it is dragged by, but for what can be pressed in there.
  let from: Spot | undefined
  function take(event: PointerEvent & { currentTarget: HTMLElement }) {
    if (!at || event.button !== 0 || (event.target instanceof Element && event.target.closest('.tools, button'))) return
    event.preventDefault()
    event.currentTarget.setPointerCapture(event.pointerId)
    from = { x: event.clientX, y: event.clientY }
    use()
  }
  function drag(event: PointerEvent) {
    if (from) put({ x: event.clientX - from.x, y: event.clientY - from.y }, 'drag')
  }
  function drop(event: PointerEvent) {
    if (from) put(event.type === 'pointerup' ? { x: event.clientX - from.x, y: event.clientY - from.y } : { x: 0, y: 0 }, 'drop')
    from = undefined
  }
  const STEPS: Record<string, [number, number]> = { ArrowLeft: [-1, 0], ArrowRight: [1, 0], ArrowUp: [0, -1], ArrowDown: [0, 1] }
  function nudge(event: KeyboardEvent) {
    const step = STEPS[event.key]
    if (!step || event.altKey || event.ctrlKey || event.metaKey) return
    event.preventDefault()
    use()
    const far = event.shiftKey ? 100 : 20
    put({ x: step[0] * far, y: step[1] * far }, 'key')
  }
</script>

<figure id="pane-{pane.id}" class:alone class:picked class:crashed class:wide={wide > 0} class:held={lies !== pane.width} class:free={at} class:tight={room < ROOMY + (at ? 24 : 0)} style:left={at && `${EDGE + at.x}px`} style:top={at && `${EDGE + at.y}px`} style:width={alone ? undefined : `${room}px`}>
  {#if !alone}
    <figcaption onpointerdown={take} onpointermove={drag} onpointerup={drop} onpointercancel={drop}>
      {#if errors > 0}
        <button class="errors" aria-label="{errors === 1 ? '1 error' : `${errors} errors`} in the {pane.width} by {pane.height} pane" title="Show them in the console" onclick={hear}>{errors > 99 ? '99+' : errors}</button>
      {/if}
      <strong title={name}>{name}</strong>
      {#if !name.startsWith(String(pane.width))}<span class="number">{pane.width}</span>{/if}
      {#if pane.own}<span class="own" title={pane.stays ? `It stays at ${pane.own}` : `The same page at ${siteOf(pane.own)}`}>{siteOf(pane.own)}</span>{/if}
      {#if pane.installed}<span class="own" title="Shown as an installed app">Installed</span>{/if}
      {#if pane.session}<span class="own" title="It has a sign-in of its own, called {pane.session}">{pane.session}</span>{/if}
      <span class="tools">
        {#if at}<button class="icon small" aria-label="Move the {pane.width} by {pane.height} pane with the arrow keys" title="Move with the arrow keys, or drag its name" onkeydown={nudge}><Icon name="move" size={14} /></button>{/if}
        {#if pixels.width / density >= 240}
          <button
            class="icon small"
            aria-label="Dark page in the {pane.width} by {pane.height} pane"
            title="Ask the page for its dark colours"
            aria-pressed={pane.scheme === 'dark'}
            onclick={() => change({ scheme: pane.scheme === 'dark' ? '' : 'dark' })}><Icon name="night" size={14} /></button
          >
        {/if}
        <button class="icon small" aria-label="Settings of the {pane.width} by {pane.height} pane" title="Settings" aria-pressed={setting} onclick={settings}><Icon name="settings" size={14} /></button>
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
    <Glass
      {page}
      pixels={drawn}
      {density}
      label="The page at {pane.width} by {pane.height}"
      typed="the {pane.width} by {pane.height} pane"
      pictures={(show) => pictures(pane.id, show)}
      show={(width, height, density) => Panes.Show(pane.id, width, height, density)}
      input={(events) => Panes.Input(pane.id, events)}
      {use}
      {ask}
      {answered}
      {tip}
      {aiming}
      {point}
    >
      {#if sight}<Veil sight={sight.kind} strength={sight.strength} scale={pixels.width / density / pane.width} />{/if}
      {#if marks || shape || pointed || laid}
        <div class="over">
          {#if laid}<Overlay {laid} pane={pane.width} zoom={pixels.width / density / pane.width} {scrolled} />{/if}
          {#if marks}<Marks {marks} scale={pixels.width / density / pane.width} />{/if}
          {#if shape && !shape.problem}<Outline {shape} scale={pixels.width / density / pane.width} />{/if}
          {#if pointed && !pointed.problem}<Outline shape={pointed} scale={pixels.width / density / pane.width} name={pointedName} parts />{/if}
        </div>
      {/if}
      <Taken {pane} scale={pixels.width / density / pane.width} keyboard={keyboard?.height ?? 0} putAway={() => void Panes.PutAway(pane.id)} />
      <span class="status" role="status">{status}</span>
    </Glass>
    {#if crashed}
      <div class="fell" style:height="{pixels.height / density}px">
        <strong role="alert">This page crashed</strong>
        <button aria-label="Reload the {pane.width} by {pane.height} pane" onclick={revive}>Reload</button>
      </div>
    {/if}
    {#if drawn.height < pixels.height}<div style:height="{(pixels.height - drawn.height) / density}px"></div>{/if}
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

  .free {
    position: absolute;
  }

  .free.picked {
    z-index: 1;
  }

  .free figcaption {
    cursor: move;
    touch-action: none;
    user-select: none;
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

  .own {
    overflow: hidden;
    color: var(--still);
    text-overflow: ellipsis;
  }

  strong {
    overflow: hidden;
    font-size: var(--large);
    font-weight: 500;
    text-overflow: ellipsis;
  }

  /* It comes first, where a narrow pane's buttons don't cover it. */
  .errors {
    flex: none;
    min-width: 24px;
    min-height: 24px;
    padding: 0 6px;
    border-color: var(--wrong);
    background: none;
    color: var(--wrong);
    font: 400 12px/20px var(--code);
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

  .frame {
    position: relative;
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
      radial-gradient(closest-side at 46% 48%, var(--accent) 82%, transparent),
      radial-gradient(closest-side at 55% 53%, var(--accent) 82%, transparent);
    opacity: 0.2;
    content: '';
    pointer-events: none;
  }

  .picked:not(.alone) .frame,
  .frame:has(:global(textarea:focus)) {
    outline: 3px solid var(--accent);
  }

  .alone .frame:has(:global(textarea:focus)) {
    outline: 0;
  }

  .crashed .frame,
  .wide:not(.alone) .frame,
  .wide:not(.alone) .frame:has(:global(textarea:focus)) {
    outline: 3px dashed var(--wrong);
  }

  /* The picture of a page that crashed is of what was there before. */
  .fell {
    position: absolute;
    inset-block-end: 0;
    display: flex;
    flex-direction: column;
    gap: 10px;
    align-items: center;
    justify-content: center;
    width: 100%;
    overflow: hidden;
    background: var(--deep);
    text-align: center;
  }

  .fell strong {
    flex: none;
    max-width: 100%;
    color: var(--wrong);
    white-space: normal;
  }

  .fell button {
    flex: none;
  }

  /* In the room there is below every pane (BELOW, in lib/layout.ts). */
  .note {
    position: absolute;
    inset-block-start: 100%;
    color: var(--wrong);
    font-size: var(--small);
    font-weight: 500;
    line-height: 20px;
    white-space: nowrap;
  }

  .over {
    position: absolute;
    inset: 0;
    overflow: hidden;
    pointer-events: none;
  }
</style>
