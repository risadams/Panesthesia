<script lang="ts">
  import { Events } from '@wailsio/runtime'
  import { tick, untrack } from 'svelte'
  import { Service as Panes, type Layer, type Layers, type Pane } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
  import { nameOf } from './devices'
  import Icon from './Icon.svelte'
  import { newestOnly } from './input'

  interface Props {
    /** The pane whose page it shows. */
    pane: Pane
    /** How often an element was picked. */
    picks: number
    /** Shows where an element is, or nothing. */
    point: (layer: number | undefined) => void
    pick: (layer: number) => void
    close: () => void
  }

  const { pane, picks, point, pick, close }: Props = $props()

  let layers = $state.raw<Layers>({ rows: [], left: 0 })
  const rows = $derived(layers.rows ?? [])
  let list: HTMLElement

  // Asked for one at a time, so that nothing that is opened is lost, and what is shown is the last.
  let asking: Promise<unknown> = Promise.resolve()
  function look(of: number, flip = 0) {
    asking = asking.then(async () => {
      if (of !== pane.id) return
      const got = await Panes.Layers(of, flip).catch(() => undefined)
      if (got && of === pane.id) layers = got
    })
    return asking
  }
  const again = newestOnly(async (of: number) => void (await look(of)))
  const id = $derived(pane.id)
  $effect(() => {
    void id
    untrack(() => again(id))
  })
  $effect(() => Events.On('grown', ({ data }) => data === pane.id && again(data)))
  $effect(() => {
    if (!picks) return
    void untrack(async () => {
      await look(id)
      await tick()
      list.querySelector('[aria-selected="true"]')?.scrollIntoView({ block: 'nearest' })
    })
  })

  // One row can be reached with Tab, and the arrows go on from there.
  let on = $state<number>()
  const stop = $derived(rows.find(({ id }) => id === on)?.id ?? rows.find(({ picked }) => picked)?.id ?? rows[0]?.id)
  async function go(to: Layer | undefined) {
    if (!to) return
    on = to.id
    point(to.id)
    await tick()
    list.querySelector<HTMLElement>('[tabindex="0"]')?.focus()
  }
  async function flip(row: Layer) {
    on = row.id
    await look(id, row.id)
    await tick()
    list.querySelector<HTMLElement>('[tabindex="0"]')?.focus()
  }

  function keys(event: KeyboardEvent, row: Layer, at: number) {
    if (event.altKey || event.ctrlKey || event.metaKey) return
    const above = () => rows.slice(0, at).findLast(({ depth }) => depth < row.depth)
    const does: Record<string, () => unknown> = {
      ArrowDown: () => go(rows[at + 1]),
      ArrowUp: () => go(rows[at - 1]),
      Home: () => go(rows[0]),
      End: () => go(rows.at(-1)),
      ArrowRight: () => (row.kids && !row.open ? flip(row) : row.open && go(rows[at + 1])),
      ArrowLeft: () => (row.open ? flip(row) : go(above())),
      Enter: () => pick(row.id),
      ' ': () => pick(row.id),
    }
    if (!does[event.key]) return
    event.preventDefault()
    void does[event.key]()
  }
</script>

<aside aria-label="Layers">
  <header>
    <h2>Layers</h2>
    <span class="number" title={nameOf(pane)}>{pane.width}</span>
    <button class="icon small" aria-label="Close the layers" title="Close" onclick={close}><Icon name="close" size={14} /></button>
  </header>
  <div role="tree" aria-label="The elements of the page" tabindex="-1" bind:this={list} onpointerleave={() => point(undefined)}>
    {#each rows as row, at (row.id)}
      <div
        class="row"
        class:hidden={row.hidden}
        role="treeitem"
        aria-level={row.depth + 1}
        aria-expanded={row.kids ? row.open : undefined}
        aria-selected={row.picked}
        tabindex={row.id === stop ? 0 : -1}
        style:padding-inline-start="{8 + Math.min(row.depth, 14) * 12}px"
        title={row.hidden ? 'Not shown on the page' : undefined}
        onclick={() => {
          on = row.id
          pick(row.id)
        }}
        ondblclick={() => row.kids && void flip(row)}
        onpointerenter={() => point(row.id)}
        onkeydown={(event) => keys(event, row, at)}
      >
        <!-- The keys open it with an arrow. -->
        <span
          class="turn"
          class:open={row.open}
          aria-hidden="true"
          onclick={(event) => {
            event.stopPropagation()
            if (row.kids) void flip(row)
          }}
          ondblclick={(event) => event.stopPropagation()}>{row.kids ? '›' : ''}</span
        ><b>{row.tag}</b><i>{row.name}</i>
        <span class="text">{row.text}</span>
      </div>
    {:else}
      <p>No page is open.</p>
    {/each}
    {#if layers.left > 0}<p>{layers.left} more. Close a part to see them.</p>{/if}
  </div>
</aside>

<style>
  aside {
    display: flex;
    flex: none;
    flex-direction: column;
    box-sizing: border-box;
    width: 264px;
    border-inline-end: 1px solid var(--line);
    background: var(--warm);
  }

  header {
    display: flex;
    flex: none;
    align-items: center;
    gap: 8px;
    height: 48px;
    padding-inline: 16px 8px;
    border-block-end: 1px solid var(--line);
  }

  h2 {
    font-size: 18px;
    line-height: 24px;
  }

  header button {
    margin-inline-start: auto;
  }

  [role='tree'] {
    flex: 1;
    min-height: 0;
    padding-block: 8px;
    overflow: auto;
    font: 400 12px/22px var(--code);
  }

  .row {
    padding-inline-end: 8px;
    overflow: hidden;
    cursor: default;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .row:hover {
    background: var(--deep);
  }

  .row[aria-selected='true'] {
    background: var(--ink);
    color: var(--paper);
  }

  .row:focus-visible {
    outline-offset: -2px;
  }

  .hidden {
    opacity: 0.65;
  }

  b {
    font-weight: 500;
  }

  i {
    color: var(--still);
    font-style: normal;
  }

  .text {
    margin-inline-start: 6px;
    color: var(--quiet);
  }

  [aria-selected='true'] i,
  [aria-selected='true'] .text {
    color: inherit;
  }

  .turn {
    display: inline-block;
    width: 16px;
    text-align: center;
  }

  .turn.open {
    transform: rotate(90deg);
  }

  p {
    padding-inline: 16px;
  }
</style>
