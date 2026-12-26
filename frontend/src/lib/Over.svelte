<!-- Which sheet the picked element is on, and what lies over it. -->
<script lang="ts">
  import { untrack } from 'svelte'
  import { Service as Panes, type Covered } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
  import Fold from './Fold.svelte'
  import { newestOnly } from './input'
  import { reasonOf } from './stacking'

  interface Props {
    pane: number
    /** Changes when what lies over it may have. */
    stamp: string
    /** Shows another element, by its number. */
    show: (layer: number) => void
    /** Shows all the sheets. */
    apart: () => void
  }

  const { pane, stamp, show, apart }: Props = $props()

  // It moves with the page, and to look takes a while.
  const REST = 500
  let found = $state.raw<Covered>()
  const look = newestOnly(async (id: number) => {
    const got = await Panes.Over(id).catch(() => undefined)
    if (id === pane) found = got
    await new Promise((done) => setTimeout(done, REST))
  })
  const wanted = $derived(`${pane} ${stamp}`)
  $effect(() => {
    void wanted
    untrack(() => look(pane))
  })

  const sheets = $derived(found?.sheets ?? [])
  const over = $derived(found?.over ?? [])
  const inside = $derived(sheets.at(found?.own ? -2 : -1))
  const own = $derived(found?.own ? sheets.at(-1) : undefined)
  const much = (share: number) => (share > 0.99 ? 'All of it' : share < 0.01 ? 'A little of it' : `${Math.round(share * 100)}% of it`)
</script>

{#if found && !found.problem && sheets.length > 0}
  <Fold name="What lies over it" says={over.length === 0 ? 'nothing' : `${over.length + found.left} ${over.length + found.left === 1 ? 'thing' : 'things'}`}>
    <div>
      {#if own && own.why !== 'page'}<p>It is a sheet of its own, {own.why === 'z-index' || own.why === 'position' ? `with ${reasonOf(own)}` : reasonOf(own)}.</p>{/if}
      {#if inside}
        <p>
          {#if inside.why === 'page'}It lies on the page itself, and on no other sheet.{:else}Nothing gets it off the sheet it is on: <button class="name" onclick={() => show(inside.layer)}>{inside.name}</button>, {reasonOf(inside)}.{/if}
        </p>
      {/if}
      <ul>
        {#each over as one (one.layer)}
          <li>
            <button class="name" onclick={() => show(one.layer)}>{one.name}</button>
            <span>{much(one.share)}, {reasonOf(one)}{#if one.clear}. It can't be seen, but takes the presses{/if}</span>
          </li>
        {/each}
      </ul>
      {#if over.length === 0}<p>Nothing does.</p>{/if}
      {#if found.left > 0}<p>And {found.left} more.</p>{/if}
      <button onclick={apart}>Pull the page apart</button>
    </div>
  </Fold>
{/if}

<style>
  div {
    display: grid;
    gap: 6px;
    justify-items: start;
  }

  p,
  ul {
    margin: 0;
  }

  ul {
    padding: 0;
    list-style: none;
  }

  li {
    padding-block: 4px;
  }

  span {
    display: block;
    color: var(--quiet);
    font-size: var(--small);
    line-height: 20px;
  }

  .name {
    min-height: 24px;
    padding: 0 6px;
    overflow-wrap: anywhere;
    font: 400 12px/20px var(--code);
    white-space: normal;
  }
</style>
