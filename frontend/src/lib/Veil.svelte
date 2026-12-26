<!-- What someone's eyes, or a screen, put between them and a page. It is drawn over the pane, so the page doesn't change. -->
<script lang="ts" module>
  // Where they look, as a share of the pane. It is the same in every pane.
  const eye = $state({ x: 0.5, y: 0.5 })
</script>

<script lang="ts">
  interface Props {
    sight: string
    /** From 0 to 1. */
    strength: number
    /** How many of the window's pixels make one of the pane's. */
    scale: number
  }

  const { sight, strength, scale }: Props = $props()

  let veil: HTMLElement

  // The pointer isn't the veil's, so it is listened for on the window.
  function look({ clientX, clientY }: PointerEvent) {
    const { left, top, width, height } = veil.getBoundingClientRect()
    const [x, y] = [(clientX - left) / width, (clientY - top) / height]
    if (x >= 0 && x <= 1 && y >= 0 && y <= 1) Object.assign(eye, { x, y })
  }
</script>

<svelte:window onpointermove={look} />

<div
  bind:this={veil}
  class="veil {sight}"
  aria-hidden="true"
  style:--x="{eye.x * 100}%"
  style:--y="{eye.y * 100}%"
  style:--strength={strength}
  style:--pixel="{scale}px"
></div>

<style>
  .veil {
    position: absolute;
    inset: 0;
    pointer-events: none;
  }

  /* The lens is clouded, and lets less blue through. */
  .cataract {
    background: rgb(226 205 160 / calc(0.1 + 0.4 * var(--strength)));
    backdrop-filter: blur(calc(var(--strength) * 4 * var(--pixel))) contrast(calc(1 - 0.4 * var(--strength))) saturate(calc(1 - 0.5 * var(--strength)));
  }

  /* What is left of it is a share of the pane's shorter side. */
  .tunnel {
    container-type: size;
  }

  .tunnel::before {
    --hole: calc((55 - 45 * var(--strength)) * 1cqmin);
    position: absolute;
    inset: 0;
    background: radial-gradient(circle at var(--x) var(--y), transparent var(--hole), rgb(0 0 0 / 0.97) calc(var(--hole) * 1.6));
    content: '';
  }

  .middle {
    container-type: size;
  }

  .middle::before {
    --blot: calc((6 + 34 * var(--strength)) * 1cqmin);
    position: absolute;
    inset: 0;
    background: rgb(120 116 110 / 0.85);
    backdrop-filter: blur(calc(10 * var(--pixel)));
    mask: radial-gradient(circle at var(--x) var(--y), #000 calc(var(--blot) * 0.6), transparent var(--blot));
    content: '';
  }

  .dim {
    background: rgb(0 0 0 / calc(0.3 + 0.6 * var(--strength)));
  }
</style>
