<!-- How the window looks: its theme, and light or dark. The pages in the panes keep their own. -->
<script lang="ts">
  import Icon from './Icon.svelte'
  import { size, sized, SIZES, usualSize } from './size.svelte'
  import { look, LOOKS, theme, useLook, useTheme, type Theme } from './theme.svelte'

  interface Props {
    /** Whether the window stays above those of other apps. */
    above: boolean
    rise: () => void
    /** Leaves only the panes, and the keys that do it too. */
    hide: () => void
    keys: string
    close: () => void
  }

  const { above, rise, hide, keys, close }: Props = $props()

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
  <div class="size" role="group" aria-labelledby="size">
    <span id="size">Size</span>
    <button class="icon" aria-label="Smaller text and buttons" title="Smaller text and buttons" disabled={size() === SIZES[0]} onclick={() => sized(false)}><Icon name="minus" size={16} /></button>
    <button title="As they were made" onclick={usualSize}>{size()}%</button>
    <button class="icon" aria-label="Larger text and buttons" title="Larger text and buttons" disabled={size() === SIZES.at(-1)} onclick={() => sized(true)}><Icon name="plus" size={16} /></button>
  </div>
  <small>Of the app. The panes keep their own zoom.</small>
  <label><input type="checkbox" checked={above} onchange={rise} /> Keep the window on top</label>
  <button class="hide" onclick={hide}>Hide the tools <kbd>{keys}</kbd></button>
</div>

<style>
  .menu {
    position: fixed;
    z-index: 8;
    inset-block-end: 12px;
    inset-inline-start: 80px;
    box-sizing: border-box;
    width: min(400px, calc(100% - 92px));
    max-height: calc(100% - 24px);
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
    padding-inline: 8px;
  }

  .size {
    display: flex;
    gap: 4px;
    align-items: center;
    margin-block-start: 12px;
  }

  .size span {
    flex: 1;
  }

  .size button:not(.icon) {
    width: 72px;
    padding: 0;
  }

  label {
    display: flex;
    gap: 8px;
    align-items: center;
    min-height: 32px;
    margin-block: 8px 4px;
  }
</style>
