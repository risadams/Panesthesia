<!-- A design, a grid and guides over a pane. The page is a picture under them, and never hears of it. -->
<script lang="ts">
  import type { Scrolled } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
  import { columns, type Laid } from './overlay'

  interface Props {
    laid: Laid
    /** How wide the pane is, in its own pixels. */
    pane: number
    /** How many of the window's pixels make one of the pane's. */
    zoom: number
    scrolled?: Scrolled
  }

  const { laid, pane, zoom, scrolled }: Props = $props()

  const scale = $derived(zoom * (scrolled?.scale ?? 1))
  const across = (x: number) => (x - (scrolled?.x ?? 0)) * scale
  const down = (y: number) => (y - (scrolled?.y ?? 0)) * scale

  function paint(canvas: HTMLCanvasElement) {
    if (laid.picture) canvas.getContext('2d')?.drawImage(laid.picture.bitmap, 0, 0)
  }
</script>

{#if laid.picture}
  {#key laid.picture}
    <canvas
      width={laid.picture.width}
      height={laid.picture.height}
      class:difference={laid.difference}
      style:left="{across(laid.x)}px"
      style:top="{down(laid.y)}px"
      style:width="{laid.width * scale}px"
      style:height="{((laid.width * laid.picture.height) / laid.picture.width) * scale}px"
      style:opacity={laid.strength / 100}
      aria-hidden="true"
      {@attach paint}
    ></canvas>
  {/key}
{/if}
{#if laid.grid}
  {#each columns(laid.grid, pane) as { x, width }, i (i)}<div class="column" style:left="{x * zoom}px" style:width="{width * zoom}px"></div>{/each}
{/if}
{#each laid.guides as { down: goesDown, at }, i (i)}
  <div class="guide" class:down={goesDown} style:left={goesDown ? `${across(at)}px` : undefined} style:top={goesDown ? undefined : `${down(at)}px`}></div>
{/each}

<style>
  canvas {
    position: absolute;
    max-width: none;
  }

  .difference {
    mix-blend-mode: difference;
  }

  .column {
    position: absolute;
    inset-block: 0;
    background: var(--still);
    opacity: 0.2;
  }

  .guide {
    position: absolute;
    inset-inline: 0;
    border-block-start: 1px solid var(--accent);
  }

  .guide.down {
    inset: 0 auto;
    border-block-start: 0;
    border-inline-start: 1px solid var(--accent);
  }
</style>
