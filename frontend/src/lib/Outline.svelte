<script lang="ts">
  import type { Shape } from '../../bindings/github.com/risadams/panesthesia/internal/panes'

  interface Props {
    shape: Shape
    /** How many of the window's pixels make one of the pane's. */
    scale: number
    /** What it is called, if that is to be said. */
    name?: string
    /** Whether its margin, padding and content are told apart. */
    parts?: boolean
  }

  const { shape, scale, name, parts = false }: Props = $props()

  const px = (sides: number[]) => sides.map((side) => `${Math.max(0, side) * shape.scale * scale}px`)
  const box = $derived(shape.box)
  const [top, right, bottom, left] = $derived(px(shape.margin))
</script>

<div class="outline" class:parts style:left="{box.x * scale}px" style:top="{box.y * scale}px" style:width="{box.width * scale}px" style:height="{box.height * scale}px">
  {#if parts}
    <i class="margin" style:inset="-{top} -{right} -{bottom} -{left}" style:border-width="{top} {right} {bottom} {left}"></i>
    <i class="padding" style:border-width={px(shape.padding.map((side, i) => side + shape.border[i])).join(' ')}></i>
  {/if}
  {#if name}<b class:under={box.y * scale < 24}>{name} <span>{Math.round(box.width / shape.scale)} × {Math.round(box.height / shape.scale)}</span></b>{/if}
</div>

<style>
  .outline {
    position: absolute;
    box-sizing: border-box;
    outline: 2px solid var(--still);
    pointer-events: none;
  }

  i {
    position: absolute;
    inset: 0;
    box-sizing: border-box;
    border-style: solid;
    opacity: 0.35;
  }

  .margin {
    border-color: var(--waiting);
  }

  .padding {
    border-color: var(--good);
    background: var(--still);
    background-clip: content-box;
  }

  b {
    position: absolute;
    inset-block-end: 100%;
    inset-inline-start: -2px;
    padding-inline: 6px;
    background: var(--still);
    color: var(--paper);
    font: 400 12px/20px var(--code);
    white-space: nowrap;
  }

  b.under {
    inset-block: 100% auto;
  }
</style>
