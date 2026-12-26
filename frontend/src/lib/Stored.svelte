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
    seen = {}
    writing = undefined
    untrack(() => look(of))
    // A page stores things without saying so.
    const again = setInterval(() => look(of), 2000)
    return () => clearInterval(again)
  })

  const keyOf = ({ kind, name, domain, path }: Item) => [kind, name, domain, path].join('\n')
  let open = $state<string>()

  // What was covered and was asked for, for as long as the pane stays the same.
  let seen = $state<Record<string, string>>({})
  async function uncover(item: Item) {
    if (id) seen[keyOf(item)] = await Panes.StoredValue(id, item)
  }

  // What is being written: something that is there, or something new.
  let writing = $state<{ item: Item; key: string; value: string }>()
  const NEW = 'new'
  async function write(item: Item) {
    if (!id) return
    // A new one is given its name first. Of one that is there, all of it is needed.
    const value = await Panes.StoredValue(id, item)
    writing = { item, key: keyOf(item), value }
  }
  const begin = () => (writing = { item: { kind: 'local', name: '', value: '', covered: false, size: 0, domain: '', path: '', expires: 0, flags: [] }, key: NEW, value: '' })
  async function save() {
    if (!writing || !id) return
    const { item, key, value } = writing
    await Panes.Store(id, item, value)
    writing = undefined
    if (key in seen) seen[key] = value
  }
  function keys(event: KeyboardEvent) {
    if (event.key === 'Escape' && !event.isComposing) writing = undefined
  }

  let emptied = $state(false)
  async function empty() {
    if (!id) return
    await Panes.ClearCaches(id)
    emptied = true
    setTimeout(() => (emptied = false), 3000)
  }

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
      <button disabled={!stored} onclick={begin}>Add</button>
      <button disabled={!stored} title="The files that the browser has kept, and the caches of this site. The cookies stay" onclick={() => change(empty())}>{emptied ? 'The caches are empty' : 'Clear the caches'}</button>
      <button disabled={items.length === 0 && !stored?.sizes?.length} onclick={() => (sure = true)}>Remove all</button>
    {/if}
  {/snippet}
  <!-- svelte-ignore a11y_no_noninteractive_tabindex -->
  <div class="scroll" tabindex="0" role="region" aria-label="What the site has stored">
    {#if !stored}
      <p>No site is open in this pane.</p>
    {:else}
      {#if writing?.key === NEW}
        <form
          aria-label="Add something"
          onsubmit={(event) => {
            event.preventDefault()
            change(save())
          }}
        >
          <select aria-label="Its kind" bind:value={writing.item.kind}>
            {#each Object.entries(KINDS) as [kind, name] (kind)}<option value={kind}>{name}</option>{/each}
          </select>
          <!-- svelte-ignore a11y_autofocus -->
          <input type="text" aria-label="Its name" placeholder="Name" bind:value={writing.item.name} onkeydown={keys} autofocus autocomplete="off" spellcheck="false" />
          <input type="text" aria-label="Its value" placeholder="Value" bind:value={writing.value} onkeydown={keys} autocomplete="off" spellcheck="false" />
          <button disabled={!writing.item.name.trim()}>Store it</button>
          <button type="button" onclick={() => (writing = undefined)}>Never mind</button>
        </form>
      {/if}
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
                  {#if writing?.key === key}
                    <!-- svelte-ignore a11y_autofocus -->
                    <textarea aria-label="Value of {item.name}" rows={writing.value.length > 80 ? 5 : 1} bind:value={writing.value} onkeydown={keys} autofocus spellcheck="false"></textarea>
                    <div class="writes">
                      <button onclick={() => change(save())}>Store it</button>
                      <button onclick={() => (writing = undefined)}>Never mind</button>
                    </div>
                  {:else if item.covered && !(key in seen)}
                    <button class="cover" aria-label="Show {item.name}" title="It may sign someone in" onclick={() => attempt(uncover(item))}>Show</button>
                  {:else}
                    <div class="shown">
                      <button aria-expanded={open === key} onclick={() => (open = open === key ? undefined : key)}>{(item.covered ? seen[key] : item.value) || '(empty)'}</button>
                      {#if item.covered}<button class="cover" aria-label="Cover {item.name}" onclick={() => delete seen[key]}>Cover</button>{/if}
                    </div>
                    {#if open === key && !item.covered && item.size > item.value.length}<small>{item.size} characters in all</small>{/if}
                  {/if}
                </td>
                <td class="about">{about(item)}</td>
                <td class="ends">
                  <button class="icon small" aria-label="Change {item.name}" title="Change its value" onclick={() => attempt(write(item))}><Icon name="build" size={14} /></button>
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
    font: 500 var(--small)/20px var(--reading);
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
    width: 64px;
  }

  .ends .icon {
    display: inline-grid;
  }

  form {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    padding: 8px 20px;
    border-block-end: 1px solid var(--line);
  }

  form input:not([type='checkbox']) {
    flex: 1 1 140px;
    min-width: 0;
    font: 400 14px/20px var(--code);
  }

  textarea {
    box-sizing: border-box;
    width: 100%;
    padding: 4px;
    border: var(--stroke) solid var(--edge);
    border-radius: var(--corner);
    background: var(--paper);
    color: inherit;
    font: inherit;
    resize: vertical;
  }

  .shown {
    display: flex;
    gap: 8px;
    align-items: start;
  }

  .shown button:first-child {
    flex: 1;
    min-width: 0;
  }

  .value .cover,
  .value .writes button {
    width: auto;
    margin-inline-start: 0;
    border-color: var(--edge);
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
