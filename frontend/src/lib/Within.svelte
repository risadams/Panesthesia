<!-- What is in a value of the console, side by side for the panes that have it. -->
<script lang="ts">
  import { SvelteMap, SvelteSet } from 'svelte/reactivity'
  import { Service as Panes, type Opened, type Pane } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
  import Icon from './Icon.svelte'
  import { reason } from './reason'
  import { differing, rowsOf, type One, type Row } from './values'
  import Within from './Within.svelte'
  import Worth from './Worth.svelte'

  interface Props {
    ones: One[]
    panes: Pane[]
    /** What it is in, which a field that is worked out is asked of. */
    self?: One[]
    deep?: number
    /** Whether only what differs is wanted, once that was chosen above this. */
    only?: boolean
    pickLogged: (held: number) => void
  }

  const { ones, panes, self, deep = 0, only, pickLogged }: Props = $props()

  const SPACE = ' '
  let all = $state.raw<Opened[]>()
  let problem = $state('')
  const asked = $derived(ones.flatMap(({ held }) => (held ? [held] : [])).join())
  $effect(() => {
    let gone = false
    Panes.Inside(asked.split(',').map(Number)).then(
      (found) => {
        if (!gone) [all, problem] = [found ?? [], '']
      },
      (error: unknown) => {
        if (!gone) problem = reason(error)
      },
    )
    return () => (gone = true)
  })

  const rows = $derived(rowsOf(all ?? []))
  const failed = $derived(all?.find((one) => one.problem)?.problem)
  const trouble = $derived(problem || (failed && reason(failed)))
  const left = $derived(Math.max(0, ...(all ?? []).map((one) => one.left)))
  let chosen = $state(false)
  const less = $derived(only ?? chosen)
  const shown = $derived(less ? differing(rows) : rows)

  // The names are the page's, and one may be "constructor", which every plain object has.
  const open = new SvelteSet<string>()
  const worked = new SvelteMap<string, One[]>()
  const askedOf = $derived(self ?? ones)

  async function work({ name }: Row) {
    const all = await Promise.all(
      askedOf.filter(({ held }) => held).map(async ({ pane, held }): Promise<One> => {
        const value = await Panes.ReadField(held, name).catch((error: unknown) => ({ kind: 'error', text: reason(error), style: '', inside: [], more: false, held: 0 }))
        return { pane, value, held: value.held }
      }),
    )
    worked.set(name, all)
  }
</script>

{#if deep === 0 && rows.some(({ differs }) => differs)}
  <label><input type="checkbox" bind:checked={chosen} /> Only what differs between the panes</label>
{/if}
{#each shown as row (row.name)}
  {@const read = worked.get(row.name)}
  {@const has = read ?? row.ones}
  {@const can = read ? read.every(({ held }) => held > 0) : row.opens}
  <div class="row" class:differs={row.differs} class:quiet={row.quiet} style:padding-inline-start="{deep * 18}px">
    {#if can}
      <button class="twist" aria-label="{open.has(row.name) ? 'Close' : 'Open'} {row.name}" aria-expanded={open.has(row.name)} onclick={() => void (open.delete(row.name) || open.add(row.name))}><Icon name="fold" size={12} /></button>
    {:else}<span class="twist"></span>{/if}
    <span class="name">{row.name}<span class="colon">:</span>{#if row.differs}{SPACE}<span class="unseen">differs</span>{/if}</span>{SPACE}
    <span class="has">
      {#if !read && row.ones.some(({ value }) => value?.kind === 'getter')}
        <button class="less" title="This runs code of the page" onclick={() => work(row)}>Read it</button>
      {:else}<Worth ones={has} {panes} />{/if}
      {#if has[0]?.value?.kind === 'element' && has[0].held}<button class="less" onclick={() => pickLogged(has[0].held)}>Pick it</button>{/if}
    </span>
  </div>
  {#if can && open.has(row.name)}
    <Within ones={has} {panes} self={row.name === '[[Prototype]]' ? askedOf : undefined} deep={deep + 1} only={less} {pickLogged} />
  {/if}
{:else}
  {#if all && !trouble}<p style:padding-inline-start="{deep * 18 + 28}px">{less && rows.length ? 'Nothing here is known to differ.' : 'There is nothing in it.'}</p>{/if}
{/each}
{#if left}<p style:padding-inline-start="{deep * 18 + 28}px">And {left} more.</p>{/if}
{#if trouble}<p style:padding-inline-start="{deep * 18 + 28}px">{trouble}</p>{/if}

<style>
  .row {
    display: flex;
    gap: 4px;
    align-items: flex-start;
    min-height: 24px;
    padding-block: 1px;
    border-inline-start: 3px solid transparent;
  }

  .row:hover {
    background: var(--warm);
  }

  .differs {
    border-inline-start-color: var(--accent);
  }

  .name {
    flex: none;
    max-width: 40%;
    overflow-wrap: anywhere;
    color: var(--named);
  }

  .quiet .name {
    color: var(--quiet);
  }

  .colon {
    color: var(--quiet);
  }

  .has {
    min-width: 0;
    margin-inline-start: 4px;
    white-space: pre-wrap;
    overflow-wrap: anywhere;
  }

  .unseen {
    position: absolute;
    clip-path: inset(50%);
  }

  label {
    display: flex;
    gap: 8px;
    align-items: center;
    min-height: 28px;
    padding-inline-start: 31px;
    font: 400 var(--small)/20px var(--reading);
  }

  p {
    color: var(--quiet);
  }
</style>
