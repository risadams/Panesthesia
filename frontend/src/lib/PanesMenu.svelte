<!-- What opens over the dock: the panes there are, the sets they are kept in, and what can be added. -->
<script module lang="ts">
  export const PARTS = { panes: 'Panes', add: 'Add a pane', sets: 'Sets of panes' } as const
  export type Part = keyof typeof PARTS
</script>

<script lang="ts">
  import type { Snippet } from 'svelte'

  interface Props {
    part: Part
    /** Missing while one pane has the canvas, when there is only the list. */
    turn?: (to: Part) => void
    children: Snippet
    close: () => void
  }

  const { part, turn, children, close }: Props = $props()

  const NAMES: [Part, string][] = [
    ['panes', 'Open now'],
    ['sets', 'Sets'],
    ['add', 'Add'],
  ]

  let menu: HTMLElement
  let room = $state(0)

  function leave(event: Event) {
    // The buttons that open it close it as well.
    if (event.target instanceof Element && !menu.contains(event.target) && !event.target.closest('[data-panes]')) close()
  }

  // The keys go here once it is open, and back to the button when it closes.
  function take(element: HTMLElement) {
    const before = document.activeElement
    element.focus()
    return () => {
      if (before instanceof HTMLElement && (document.activeElement === document.body || element.contains(document.activeElement))) before.focus()
    }
  }

  // It may be taller than the canvas, but not than what is above the dock.
  function measure(element: HTMLElement) {
    const canvas = element.offsetParent
    if (!canvas) return
    const observer = new ResizeObserver(() => (room = canvas.getBoundingClientRect().bottom - 76))
    observer.observe(canvas)
    return () => observer.disconnect()
  }
</script>

<svelte:window onpointerdown={leave} onkeydown={(event) => event.key === 'Escape' && close()} />

<div class="menu" class:wide={part === 'add'} style:max-height="{room}px" role="dialog" aria-label={PARTS[part]} tabindex="-1" bind:this={menu} {@attach take} {@attach measure}>
  {#if turn}
    <div class="group" role="group" aria-label="Panes menu shows">
      {#each NAMES as [id, name] (id)}<button aria-pressed={part === id} onclick={() => turn(id)}>{name}</button>{/each}
    </div>
  {/if}
  {@render children()}
</div>

<style>
  .menu {
    position: absolute;
    z-index: 6;
    inset-block-end: 68px;
    inset-inline-start: 50%;
    box-sizing: border-box;
    width: min(460px, 100% - 24px);
    padding: 12px;
    overflow: auto;
    border: var(--stroke) solid var(--edge);
    border-radius: var(--corner-large);
    outline: 0;
    background: var(--paper);
    box-shadow: 0 10px 36px #0004;
    translate: -50%;
  }

  .wide {
    width: min(1000px, 100% - 24px);
  }

  .group {
    width: fit-content;
    margin-block-end: 12px;
  }
</style>
