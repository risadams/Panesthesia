<script lang="ts">
  import type { Pane, Turn } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
  import { nameOf } from './devices'
  import { scale } from './ruler'

  interface Props {
    panes: Pane[]
    /** The pane that was used last. */
    used?: number
    /** Where the site that is open changes. */
    turns: Turn[]
    /** Whether a site is open at all. */
    open: boolean
    pick: (id: number) => void
    resize: (pane: Pane, width: number) => void
    add: (width: number) => void
    /** Looks again at where the site changes, which it may have been told otherwise meanwhile. */
    look: () => void
  }

  const { panes, used, turns, open, pick, resize, add, look }: Props = $props()

  let ruler: HTMLElement
  let room = $state(0)
  // While one is dragged the scale stays, or it would run from under the pointer.
  let held = $state.raw<{ id: number; scale: ReturnType<typeof scale> }>()
  const now = $derived(held?.scale ?? scale([...panes, ...turns].map(({ width }) => width)))
  const left = (width: number) => `${now.at(width) * 100}%`
  /** Marks that are too close together would have their numbers on top of each other. */
  const spoken = $derived.by(() => {
    let last = -Infinity
    return turns.map(({ width }) => {
      const at = now.at(width) * room
      const fits = at - last >= 36
      if (fits) last = at
      return fits
    })
  })

  function press(event: PointerEvent, pane: Pane) {
    if (event.button !== 0) return
    ;(event.currentTarget as HTMLElement).setPointerCapture(event.pointerId)
    held = { id: pane.id, scale: now }
    pick(pane.id)
  }

  function move(event: PointerEvent, pane: Pane) {
    if (held?.id !== pane.id || event.movementX === 0) return
    const { left, width } = ruler.getBoundingClientRect()
    resize(pane, now.width((event.clientX - left) / width))
  }

  function keys(event: KeyboardEvent, pane: Pane) {
    const step = { ArrowLeft: -1, ArrowDown: -1, ArrowRight: 1, ArrowUp: 1 }[event.key]
    if (!step || event.altKey || event.ctrlKey || event.metaKey) return
    event.preventDefault()
    resize(pane, pane.width + step * (event.shiftKey ? 10 : 1))
  }
</script>

<div class="ruler" role="group" aria-label="Widths" onpointerenter={look}>
  <div class="scale" bind:this={ruler} bind:clientWidth={room}>
    {#each turns as { width, files }, i (width)}
      <span class="band" class:odd={i % 2 === 0} style:left={left(width)} style:right={turns[i + 1] ? `${(1 - now.at(turns[i + 1].width)) * 100}%` : '-24px'}></span>
      <button class="turn" style:left={left(width)} aria-label="New pane at {width}, where the site changes" title="The site changes at {width}, in {files?.join(' and ')}. Press to add a pane this wide" onclick={() => add(width)}>
        {spoken[i] ? width : ''}
      </button>
    {/each}
    {#if open && turns.length === 0}<span class="none">This page's CSS has no breakpoints</span>{/if}
    {#each panes as pane (pane.id)}
      <span
        class="dot"
        class:on={pane.id === used}
        style:left={left(pane.width)}
        role="slider"
        tabindex="0"
        aria-label={nameOf(pane)}
        aria-valuenow={pane.width}
        aria-valuemin={200}
        aria-valuemax={4000}
        title="{nameOf(pane)}, {pane.width} wide. Drag to change it"
        onpointerdown={(event) => press(event, pane)}
        onpointermove={(event) => move(event, pane)}
        onpointerup={() => (held = undefined)}
        onpointercancel={() => (held = undefined)}
        onkeydown={(event) => keys(event, pane)}
      ></span>
    {/each}
  </div>
</div>

<style>
  .ruler {
    box-sizing: border-box;
    flex: none;
    height: 40px;
    padding-inline: 24px;
    overflow: hidden;
    border-block-end: 1px solid var(--line);
    background: var(--warm);
  }

  .scale {
    position: relative;
    height: 100%;
    background: repeating-linear-gradient(90deg, var(--edge) 0 1px, transparent 1px 2.5%) 0 100% / 100% 6px no-repeat;
  }

  .band,
  .turn,
  .dot,
  .none {
    position: absolute;
  }

  .band {
    inset-block: 0;
    background: var(--teal);
    opacity: 0.08;
  }

  .band.odd {
    opacity: 0.16;
  }

  .turn {
    inset-block: 0 14px;
    min-width: 12px;
    min-height: 0;
    padding: 0 6px;
    border: 0;
    border-inline-start: 2px solid var(--teal);
    border-radius: 0;
    background: none;
    color: var(--ink);
    font: 400 12px/20px var(--code);
    text-align: start;
  }

  .turn:hover:not(:disabled) {
    border-color: var(--teal);
    background: var(--teal);
    color: var(--paper);
  }

  .none {
    inset-block-start: 2px;
    color: var(--quiet);
    font-size: 14px;
    line-height: 20px;
  }

  .dot {
    inset-block-end: 0;
    display: grid;
    place-items: center;
    width: 24px;
    height: 20px;
    margin-inline-start: -12px;
    border-radius: 4px;
    cursor: ew-resize;
    touch-action: none;
  }

  .dot::before {
    width: 10px;
    height: 10px;
    border-radius: 50%;
    background: var(--rose);
    content: '';
  }

  .dot:hover::before {
    width: 14px;
    height: 14px;
  }

  .dot.on::before {
    box-shadow:
      0 0 0 2px var(--warm),
      0 0 0 4px var(--rose);
  }

  .dot:focus-visible {
    outline-offset: -2px;
  }
</style>
