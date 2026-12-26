<!-- What is marked on a page, drawn over it, so that it can be read however small the pane is. -->
<script lang="ts">
  import type { Marks } from '../../bindings/github.com/risadams/panesthesia/internal/panes'

  interface Props {
    marks: Marks
    /** How many of the window's pixels make one of the pane's. */
    scale: number
  }

  const { marks, scale }: Props = $props()

  const ROOM = 28 // What a label needs, or it lies over the next one.
  // One path is far quicker to draw than a thousand boxes.
  const boxes = $derived((marks.boxes ?? []).map(({ x, y, width, height }) => `M${x} ${y}h${width}v${height}h${-width}z`).join(''))
</script>

{#if boxes}<svg aria-hidden="true"><path d={boxes} transform="scale({scale})" /></svg>{/if}
{#each marks.marks ?? [] as { kind, label, bad, box }, i (i)}
  <div class="mark {kind}" class:bad style:left="{box.x * scale}px" style:top="{box.y * scale}px" style:width="{box.width * scale}px" style:height="{box.height * scale}px">
    {#if box.width * scale >= ROOM || kind === 'order'}<b>{label}</b>{/if}
  </div>
{/each}

<style>
  svg {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    pointer-events: none;
  }

  path {
    fill: none;
    opacity: 0.6;
    stroke: var(--still);
    stroke-width: 1px;
    vector-effect: non-scaling-stroke;
  }

  .mark {
    --mark: var(--still);
    position: absolute;
    box-sizing: border-box;
    outline: 2px solid var(--mark);
    pointer-events: none;
  }

  .bad {
    --mark: var(--wrong);
  }

  b {
    position: absolute;
    inset-block-start: -2px;
    inset-inline-end: -2px;
    padding-inline: 4px;
    background: var(--mark);
    color: var(--paper);
    font: 400 12px/16px var(--code);
    white-space: nowrap;
  }

  .headings b,
  .order b {
    inset-inline: -2px auto;
  }

  .order b {
    border-radius: 0 0 8px;
  }
</style>
