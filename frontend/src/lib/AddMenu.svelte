<script lang="ts">
  import { DEVICES, ownSize, type Wanted } from './devices'

  interface Props {
    add: (wanted: Wanted) => void
    /** Removes every pane but the one that was used last. Missing if there is nothing to remove. */
    keepOne?: () => void
    close: () => void
  }

  const { add, keepOne, close }: Props = $props()

  let width = $state(1100)
  let height = $state(800)
  let menu: HTMLElement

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

<div class="menu" role="dialog" aria-label="Add a pane" bind:this={menu} {@attach take}>
  {#each DEVICES as { group, all } (group)}
    <section>
      <h3>{group}</h3>
      {#each all as { name, pane } (name)}
        <button onclick={() => add(pane)}>{name} <span class="number">{pane.width} × {pane.height}</span></button>
      {/each}
    </section>
  {/each}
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
    inset-block-start: 48px;
    inset-inline-start: 12px;
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(210px, 1fr));
    gap: 12px 20px;
    box-sizing: border-box;
    width: 720px;
    max-width: calc(100% - 24px);
    max-height: calc(100% - 60px);
    padding: 16px;
    overflow: auto;
    border: 1px solid var(--edge);
    border-radius: 6px;
    background: var(--paper);
  }

  h3 {
    margin-block-end: 4px;
    color: var(--teal);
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
    font-size: 14px;
  }

  .end {
    margin-inline-start: auto;
  }
</style>
