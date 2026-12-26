<script lang="ts">
  import type { Pane } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
  import { nameOf } from './devices'
  import Icon from './Icon.svelte'

  interface Props {
    panes: Pane[]
    /** The pane that was used last. */
    used?: number
    /** The one that has the whole canvas, if one has. */
    focus?: number
    /** What is worth saying about a pane besides its width. */
    state: (pane: Pane) => string
    pick: (id: number) => void
    focusOn: (id: number) => void
    remove: (id: number) => void
  }

  const { panes, used, focus, state, pick, focusOn, remove }: Props = $props()
</script>

<aside aria-label="Panes">
  <header>
    <h2>Panes</h2>
    <span class="number">{focus ? `1 awake, ${panes.length - 1} asleep` : `${panes.length} awake`}</span>
  </header>
  <ul>
    {#each panes as pane (pane.id)}
      {@const name = nameOf(pane)}
      <li class:on={pane.id === used} class:asleep={focus !== undefined && focus !== pane.id}>
        <button class="name" aria-pressed={pane.id === used} onclick={() => pick(pane.id)}>
          <span class="dot"></span><span class="words">{name}</span><span class="number">{state(pane)}</span>
        </button>
        <button class="icon small" aria-label="Focus on {name}" title="Focus" onclick={() => focusOn(pane.id)}><Icon name="focus" size={14} /></button>
        <button class="icon small" aria-label="Remove {name}" title="Remove" onclick={() => remove(pane.id)}><Icon name="close" size={14} /></button>
      </li>
    {:else}
      <li>There are none.</li>
    {/each}
  </ul>
</aside>

<style>
  aside {
    flex: none;
    box-sizing: border-box;
    width: 264px;
    padding: 12px;
    overflow: auto;
    border-inline-end: 1px solid var(--line);
    background: var(--warm);
  }

  header {
    display: flex;
    align-items: baseline;
    justify-content: space-between;
    margin-block-end: 8px;
    padding-inline: 6px;
  }

  ul {
    display: grid;
    gap: 2px;
    margin: 0;
    padding: 0;
    list-style: none;
  }

  li {
    display: flex;
    align-items: center;
    padding-inline-end: 4px;
    border-radius: var(--corner);
  }

  li.on {
    background: var(--deep);
  }

  .name {
    display: flex;
    flex: 1;
    align-items: center;
    gap: 8px;
    min-width: 0;
    padding: 0 6px;
    border-color: transparent;
    background: none;
    text-align: start;
  }

  .words {
    flex: 1;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .dot {
    box-sizing: border-box;
    flex: none;
    width: 10px;
    height: 10px;
    border: 2px solid var(--accent);
    border-radius: 50%;
  }

  .on .dot {
    background: var(--accent);
  }

  .asleep {
    color: var(--quiet);
  }

  .asleep .dot {
    border-color: var(--edge);
    background: none;
  }
</style>
