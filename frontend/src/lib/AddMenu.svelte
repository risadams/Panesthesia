<script lang="ts">
  import { DEVICES, ofDevice, ownSize, type Wanted } from './devices'
  import { mine } from './mine.svelte'
  import { namedLike } from './named'

  interface Props {
    add: (wanted: Wanted) => void
    /** The widths at which the site that is open changes. */
    turns: number[]
    /** Whether a site is open at all. */
    open: boolean
    /** Removes every pane but the one that was used last. Missing if there is nothing to remove. */
    keepOne?: () => void
    close: () => void
  }

  const { add, turns, open, keepOne, close }: Props = $props()

  let width = $state(1100)
  let height = $state(800)
  let menu: HTMLElement
  let typed = $state('')

  function own(event: SubmitEvent) {
    event.preventDefault()
    add(ownSize(width, height))
  }

  function leave(event: Event) {
    // The button that opens it closes it as well.
    if (event.target instanceof Element && !menu.contains(event.target) && !event.target.closest('[aria-expanded]')) close()
  }

  // The keys go here once it is open, and back to the button when it closes.
  function take(element: HTMLElement) {
    const before = document.activeElement
    element.querySelector('button')?.focus()
    return () => {
      if (before instanceof HTMLElement && (document.activeElement === document.body || element.contains(document.activeElement))) before.focus()
    }
  }
</script>

<svelte:window onpointerdown={leave} onkeydown={(event) => event.key === 'Escape' && close()} />

<div class="menu" style:width="{(DEVICES.length + (open ? 1 : 0) + (mine.devices.length > 0 ? 1 : 0)) * 240}px" role="dialog" aria-label="Add a pane" bind:this={menu} {@attach take}>
  {#if open}
    <section>
      <h3>Where the site changes</h3>
      {#each turns.slice(0, 6) as width (width)}
        <button onclick={() => add(ownSize(width, 900))}>From {width} <span class="number">{width} × 900</span></button>
      {:else}
        <p>This page's CSS has no breakpoints.</p>
      {/each}
    </section>
  {/if}
  {#each DEVICES as { group, all } (group)}
    <section>
      <h3>{group}</h3>
      {#each all as { name, pane } (name)}
        <button onclick={() => add(pane)}>{name} <span class="number">{pane.width} × {pane.height}</span></button>
      {/each}
    </section>
  {/each}
  {#if mine.devices.length > 0}
    <section>
      <h3>Your own</h3>
      {#each mine.devices as device (device.name)}
        <button title={device.name} onclick={() => add(ofDevice(device))}><span class="named">{device.name}</span> <span class="number">{device.width} × {device.height}</span></button>
      {/each}
    </section>
  {/if}
  <section class="by-name">
    <h3>By name</h3>
    <input type="search" aria-label="Find a device" placeholder="iPhone, Pixel, foldable…" autocomplete="off" spellcheck="false" bind:value={typed} />
    <!-- svelte-ignore a11y_no_noninteractive_tabindex -->
    <div tabindex="0" role="region" aria-label="Devices by name">
      {#each namedLike(typed) as { name, pane } (name)}
        <button title={name} onclick={() => add(pane)}><span class="named">{name}</span> <span class="number">{pane.width} × {pane.height}</span></button>
      {:else}
        <p>There is none like that. Give its size below.</p>
      {/each}
    </div>
  </section>
  <form onsubmit={own}>
    <span>Your own size</span>
    <input aria-label="Width" type="number" min="200" max="4000" required bind:value={width} />
    by
    <input aria-label="Height" type="number" min="200" max="4000" required bind:value={height} />
    <button>Add</button>
    {#if keepOne}<button type="button" class="end" onclick={keepOne}>Keep only the picked pane</button>{/if}
  </form>
</div>

<style>
  .menu {
    position: absolute;
    z-index: 6;
    inset-block-start: var(--bar, 48px);
    inset-inline-start: 12px;
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
    gap: 12px 20px;
    box-sizing: border-box;
    max-width: calc(100% - 24px);
    max-height: calc(100% - var(--bar, 48px) - 12px);
    padding: 16px;
    overflow: auto;
    border: var(--stroke) solid var(--edge);
    border-radius: var(--corner-large);
    background: var(--paper);
  }

  h3 {
    margin-block-end: 4px;
    color: var(--still);
  }

  p {
    padding-inline: 12px;
    color: var(--quiet);
  }

  section button {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    width: 100%;
    border-color: transparent;
    background: none;
  }

  .by-name {
    display: flex;
    grid-column: 1 / -1;
    flex-wrap: wrap;
    align-items: center;
    gap: 4px 16px;
    padding-block-start: 12px;
    border-block-start: 1px dashed var(--line);
  }

  .by-name h3 {
    margin: 0;
  }

  .by-name input {
    flex: 0 1 260px;
  }

  .by-name div {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(290px, 1fr));
    flex: 1 1 100%;
    align-content: start;
    column-gap: 12px;
    height: 172px;
    overflow: auto;
  }

  /* Someone's own name can be a long one. */
  .named {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  section .number {
    flex: none;
  }

  section button:hover {
    background: var(--deep);
  }

  form {
    display: flex;
    grid-column: 1 / -1;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px;
    padding-block-start: 12px;
    border-block-start: 1px dashed var(--line);
  }

  input {
    width: 88px;
    font-family: var(--code);
    font-size: var(--small);
  }

  .end {
    margin-inline-start: auto;
  }
</style>
