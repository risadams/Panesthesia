<script lang="ts">
  import type { Pane, Turn } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
  import { spell, steps } from './ruler'

  interface Props {
    pane: Pane
    /** How many of the window's pixels one of the page's is drawn as. */
    scale: number
    /** Where the site that is open changes. */
    turns: Turn[]
    resize: (width: number) => void
    /** Makes it this much wider than it is, or is about to be. */
    widen: (by: number) => void
    /** Says when its end is taken hold of, and when it is let go of. */
    hold: (on: boolean) => void
    add: (width: number) => void
    /** Looks again at where the site changes, which it may have been told otherwise meanwhile. */
    look: () => void
  }

  const { pane, scale, turns, resize, widen, hold, add, look }: Props = $props()

  const passed = $derived(turns.filter(({ width }) => width <= pane.width))
  const step = $derived(steps(scale))
  const spelled = $derived(
    spell(
      pane.width,
      scale,
      passed.map(({ width }) => width),
    ),
  )

  // The canvas keeps its zoom while this is dragged, so the scale at the start is good until the end.
  let from: { x: number; width: number } | undefined

  function press(event: PointerEvent) {
    if (event.button !== 0) return
    ;(event.currentTarget as HTMLElement).setPointerCapture(event.pointerId)
    from = { x: event.clientX, width: pane.width }
    hold(true)
  }

  function move(event: PointerEvent) {
    if (from && event.movementX !== 0) resize(Math.round(from.width + (event.clientX - from.x) / scale))
  }

  function letGo() {
    from = undefined
    hold(false)
  }

  function keys(event: KeyboardEvent) {
    const step = { ArrowLeft: -1, ArrowDown: -1, ArrowRight: 1, ArrowUp: 1 }[event.key]
    if (!step || event.altKey || event.ctrlKey || event.metaKey) return
    event.preventDefault()
    widen(step * (event.shiftKey ? 10 : 1))
  }
</script>

<div
  class="ruler"
  role="group"
  aria-label="Ruler of the {pane.width} by {pane.height} pane"
  style:--number="{step.number * scale}px"
  style:--tick="{step.tick * scale}px"
  onpointerenter={look}
>
  {#each passed as { width }, i (width)}
    {#if i % 2 === 0}<span class="band" style:left="{width * scale}px" style:width="{((passed[i + 1]?.width ?? pane.width) - width) * scale}px"></span>{/if}
  {/each}
  {#each spelled.numbers as at (at)}<span class="at" aria-hidden="true" style:left="{at * scale}px">{at}</span>{/each}
  <!-- Every pane has these, so Tab passes them by. Add a pane has the same ones for the keys. -->
  {#each passed as { width, files }, i (width)}
    <button
      class="turn"
      class:before={spelled.sides[i] === 'before'}
      tabindex="-1"
      style:left="{width * scale}px"
      aria-label="New pane at {width}, where the site changes"
      title="The site changes at {width}, in {files?.join(' and ')}. Press to add a pane this wide"
      onclick={() => add(width)}
    >
      {#if spelled.sides[i]}<span>{width}</span>{/if}
    </button>
  {/each}
  <span
    class="end"
    role="slider"
    tabindex="0"
    aria-label="Width"
    aria-valuenow={pane.width}
    aria-valuemin={200}
    aria-valuemax={4000}
    title="{pane.width} wide. Drag to change it"
    onpointerdown={press}
    onpointermove={move}
    onlostpointercapture={letGo}
    onkeydown={keys}
  ></span>
</div>

<style>
  .ruler {
    position: relative;
    box-sizing: border-box;
    height: 24px;
    border-block-end: 1px solid var(--edge);
    background:
      repeating-linear-gradient(90deg, var(--edge) 0 1px, transparent 1px var(--number)) 0 100% / 100% 9px no-repeat,
      repeating-linear-gradient(90deg, var(--edge) 0 1px, transparent 1px var(--tick)) 0 100% / 100% 5px no-repeat,
      var(--warm);
    font: 400 12px/16px var(--code);
    white-space: nowrap;
  }

  .band,
  .at,
  .turn,
  .end {
    position: absolute;
    inset-block: 0;
  }

  .band {
    background: var(--still);
    opacity: 0.08;
  }

  .at {
    padding-inline-start: 4px;
    color: var(--quiet);
  }

  .turn {
    min-width: 8px;
    min-height: 0;
    padding: 0;
    border: 0;
    border-inline-start: 2px solid var(--still);
    border-radius: 0;
    background: none;
    color: var(--paper);
    font: inherit;
    text-align: start;
  }

  .turn.before {
    border-inline-start: 0;
    border-inline-end: 2px solid var(--still);
    transform: translateX(-100%);
  }

  .turn span {
    display: block;
    height: 16px;
    margin-block-end: 7px;
    padding-inline: 3px 4px;
    background: var(--still);
  }

  /* The ruler's end may lie over the last of it. */
  .before span {
    padding-inline: 3px 7px;
  }

  .turn:hover:not(:disabled) {
    border-color: var(--ink);
  }

  .turn:hover span {
    background: var(--ink);
  }

  .end {
    inset-inline-end: -12px;
    display: grid;
    place-items: center;
    width: 24px;
    border-radius: var(--corner);
    cursor: ew-resize;
    touch-action: none;
  }

  .end::before {
    width: 10px;
    height: 10px;
    border-radius: 50%;
    background: var(--accent);
    box-shadow: 0 0 0 2px var(--paper);
    content: '';
  }

  .end:hover::before {
    width: 14px;
    height: 14px;
  }

  .end:focus-visible {
    outline-offset: -2px;
  }
</style>
