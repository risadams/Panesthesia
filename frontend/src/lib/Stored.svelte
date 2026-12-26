<script lang="ts">
  import { untrack } from 'svelte'
  import { Service as Panes, type Item, type Pane, type Stored } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
  import Bench, { type Tabs } from './Bench.svelte'
  import Icon from './Icon.svelte'
  import { newestOnly } from './input'
  import { bytes } from './network'

  interface Props {
    /** The pane whose site it is, if there is one. */
    pane?: Pane
    tabs: Tabs
    /** Does something, and says so if it fails. */
    attempt: (work: Promise<unknown>) => void
    close: () => void
  }

  const { pane, tabs, attempt, close }: Props = $props()

  const KINDS: Record<string, string> = { cookie: 'Cookie', local: 'Local', session: 'Session' }
  const date = new Intl.DateTimeFormat(undefined, { dateStyle: 'medium', timeStyle: 'short' })

  let stored = $state.raw<Stored>()
  const items = $derived(stored?.items ?? [])
  const id = $derived(pane?.id)
  // It signs people out, so it is asked about first.
  let sure = $state(false)
  const look = newestOnly(async (of: number | undefined) => {
    const got = of ? await Panes.Stored(of).catch(() => undefined) : undefined // It has no site open.
    if (of === id) stored = got
  })
  $effect(() => {
    const of = id
    sure = false // That was asked about another pane.
    untrack(() => look(of))
    // A page stores things without saying so.
    const again = setInterval(() => look(of), 2000)
    return () => clearInterval(again)
  })

  const keyOf = ({ kind, name, domain, path }: Item) => [kind, name, domain, path].join('\n')
  let open = $state<string>()

  function change(work: Promise<unknown>) {
    attempt(work.finally(() => look(id)))
  }

  function about({ kind, domain, path, expires, flags }: Item) {
    if (kind !== 'cookie') return ''
    return [expires ? `until ${date.format(expires * 1000)}` : 'until the browser quits', `${domain}${path}`, ...(flags ?? [])].join(', ')
  }
</script>

<Bench title="Stored" about={stored ? `${stored.site}. ${stored.session ? `Only panes with the sign-in ${stored.session} share it` : 'Panes without a sign-in of their own share it'}, but for Session, which is of the ${pane?.width} pane` : ''} {tabs} {close}>
  {#snippet controls()}
    {#if sure}
      <span>It signs you out, too.</span>
      <button
        class="main"
        onclick={() => {
          sure = false
          if (id) change(Panes.ClearSite(id))
        }}>Remove all of it</button
      >
      <button onclick={() => (sure = false)}>Keep it</button>
    {:else}
      <button disabled={items.length === 0 && !stored?.sizes?.length} onclick={() => (sure = true)}>Remove all</button>
    {/if}
  {/snippet}
  <!-- svelte-ignore a11y_no_noninteractive_tabindex -->
  <div class="scroll" tabindex="0" role="region" aria-label="What the site has stored">
    {#if !stored}
      <p>No site is open in this pane.</p>
    {:else}
      {#if stored.sizes?.length}
        <p>It also has {stored.sizes.map(({ name, size }) => `${name} (${bytes(size)})`).join(', ')}.</p>
      {/if}
      {#if items.length === 0}
        <p>There are no cookies, and nothing in local or session storage.</p>
      {:else}
        <table>
          <thead>
            <tr><th scope="col">Name</th><th scope="col">Kind</th><th scope="col">Value</th><th scope="col">About it</th><td></td></tr>
          </thead>
          <tbody>
            {#each items as item (keyOf(item))}
              {@const key = keyOf(item)}
              <tr>
                <th scope="row" title={item.name}>{item.name}</th>
                <td>{KINDS[item.kind] ?? item.kind}</td>
                <td class="value" class:open={open === key}>
                  <button aria-expanded={open === key} onclick={() => (open = open === key ? undefined : key)}>{item.value || '(empty)'}</button>
                  {#if open === key && item.size > item.value.length}<small>{item.size} characters in all</small>{/if}
                </td>
                <td class="about">{about(item)}</td>
                <td>
                  <button class="icon small" aria-label="Remove {item.name}" title="Remove" onclick={() => pane && change(Panes.Unstore(pane.id, item))}><Icon name="close" size={14} /></button>
                </td>
              </tr>
            {/each}
          </tbody>
        </table>
        {#if stored.left > 0}<p>And {stored.left} more.</p>{/if}
      {/if}
    {/if}
  </div>
</Bench>

<style>
  .scroll {
    flex: 1;
    min-height: 0;
    overflow: auto;
    background: var(--paper);
    user-select: text;
  }

  .scroll:focus-visible {
    outline-offset: -2px;
  }

  p {
    padding: 8px 20px;
  }

  table {
    width: 100%;
    table-layout: fixed;
    border-spacing: 0;
    font: 400 12px/20px var(--code);
  }

  thead th,
  thead td {
    position: sticky;
    z-index: 1;
    inset-block-start: 0;
    background: var(--paper);
    color: var(--quiet);
    font: 500 14px/20px var(--reading);
  }

  th,
  td {
    padding: 4px 8px;
    border-block-end: 1px solid var(--line);
    overflow: hidden;
    text-align: start;
    text-overflow: ellipsis;
    vertical-align: top;
    white-space: nowrap;
  }

  tbody th,
  tbody td {
    line-height: 24px;
  }

  th:first-child {
    width: 18%;
    padding-inline-start: 20px;
  }

  th:nth-child(2) {
    width: 72px;
  }

  th:nth-child(4) {
    width: 34%;
  }

  thead td {
    width: 40px;
  }

  .value button {
    width: 100%;
    min-height: 24px;
    padding: 0 4px;
    margin-inline-start: -4px;
    overflow: hidden;
    border-color: transparent;
    background: none;
    font: inherit;
    text-align: start;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .value.open button {
    overflow-wrap: anywhere;
    white-space: pre-wrap;
  }

  .about {
    color: var(--quiet);
    white-space: normal;
  }

  small {
    color: var(--quiet);
    font-size: 12px;
  }
</style>
