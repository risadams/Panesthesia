<!-- How the window looks: its theme, and light or dark. The pages in the panes keep their own. -->
<script lang="ts">
  import { look, LOOKS, theme, useLook, useTheme, type Theme } from './theme.svelte'

  const { close }: { close: () => void } = $props()

  const MODES: [Theme, string][] = [
    ['light', 'Light'],
    ['dark', 'Dark'],
    ['', 'As this computer'],
  ]

  let menu: HTMLElement

  function leave(event: Event) {
    // The button that opens it closes it as well.
    if (event.target instanceof Element && !menu.contains(event.target) && !event.target.closest('[aria-expanded]')) close()
  }

  // The keys go here once it is open, and back to the button when it closes.
  function take(element: HTMLElement) {
    const before = document.activeElement
    element.querySelector<HTMLElement>('[aria-pressed="true"]')?.focus()
    return () => {
      if (before instanceof HTMLElement && (document.activeElement === document.body || element.contains(document.activeElement))) before.focus()
    }
  }
</script>

<svelte:window onpointerdown={leave} onkeydown={(event) => event.key === 'Escape' && close()} />

<div class="menu" role="dialog" aria-label="Look" bind:this={menu} {@attach take}>
  <h2>Look</h2>
  <div class="looks" role="group" aria-label="Theme">
    {#each LOOKS as { id, name, about, font, swatch } (id)}
      <button aria-pressed={look() === id} onclick={() => useLook(id)}>
        <span class="swatch" aria-hidden="true">{#each swatch as colour (colour)}<i style:background={colour}></i>{/each}</span>
        <span><strong style:font-family="'{font}'">{name}</strong><small>{about}</small></span>
      </button>
    {/each}
  </div>
  <div class="group" role="group" aria-label="Light or dark">
    {#each MODES as [mode, name] (mode)}<button aria-pressed={theme() === mode} onclick={() => useTheme(mode)}>{name}</button>{/each}
  </div>
</div>

<style>
  .menu {
    position: fixed;
    z-index: 8;
    inset-block-start: 56px;
    inset-inline-end: 12px;
    box-sizing: border-box;
    width: min(400px, calc(100% - 24px));
    max-height: calc(100% - 68px);
    padding: 16px;
    overflow: auto;
    border: var(--stroke) solid var(--edge);
    border-radius: var(--corner-large);
    background: var(--paper);
    box-shadow: 0 10px 36px #0004;
  }

  .looks {
    display: grid;
    gap: 4px;
    margin-block: 12px 16px;
  }

  .looks button {
    display: flex;
    gap: 12px;
    align-items: center;
    padding: 8px;
    border-color: transparent;
    background: none;
    font-weight: 400;
    letter-spacing: 0;
    text-align: start;
    white-space: normal;
  }

  .looks button:hover {
    background: var(--warm);
  }

  .looks button[aria-pressed='true'] {
    border-color: var(--edge);
    background: var(--deep);
  }

  .looks strong,
  .looks small {
    display: block;
  }

  .looks strong {
    font-weight: 600;
  }

  .swatch {
    display: flex;
    flex: none;
    border: 1px solid var(--edge);
  }

  i {
    width: 9px;
    height: 32px;
  }

  i:first-child {
    width: 18px;
  }

  .group button {
    flex: 1;
  }
</style>
