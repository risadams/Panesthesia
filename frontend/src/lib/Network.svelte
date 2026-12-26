<script lang="ts">
  import { Events } from '@wailsio/runtime'
  import { Service as Panes, type Pane, type Request } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
  import Bench, { type Tabs } from './Bench.svelte'
  import { nameOf } from './devices'
  import RequestHeaders from './RequestHeaders.svelte'
  import { newestOnly } from './input'
  import { has, kindOf, KINDS } from './narrow'
  import { answer, bytes, rowsOf, time, wrong } from './network'

  interface Props {
    panes: Pane[]
    tabs: Tabs
    pick: (id: number) => void
    close: () => void
  }

  const { panes, tabs, pick, close }: Props = $props()

  let requests = $state.raw<Request[]>([])
  const look = newestOnly(async () => void (requests = (await Panes.Requests()) ?? []))
  $effect(() => {
    look(undefined)
    return Events.On('fetched', () => look(undefined))
  })

  let onlyWrong = $state(false)
  let kind = $state('')
  let typed = $state('')
  const rows = $derived(rowsOf(requests).filter((row) => (!onlyWrong || row.wrong) && (!kind || kindOf(row.kind) === kind) && has(typed, row.method, row.address, row.kind, row.answer)))
  let open = $state<number>()
  /** The pane whose headers are shown, of the request that is open. */
  let headed = $state<number>()

  /** The panes that asked for it, unless they all did. */
  function by(ids: number[]) {
    if (ids.length === panes.length && ids.length > 1) return 'Every pane'
    return panes
      .filter(({ id }) => ids.includes(id))
      .map(({ width }) => width)
      .join(', ')
  }
</script>

<Bench title="Network" about="Every pane, since its page was opened" {tabs} {close}>
  {#snippet controls()}
    <input type="search" aria-label="Find a request" placeholder="Find a request" bind:value={typed} autocomplete="off" spellcheck="false" />
    <select aria-label="Kind" bind:value={kind}>
      <option value="">Every kind</option>
      {#each [...Object.keys(KINDS), 'Other'] as name (name)}<option value={name}>{name}</option>{/each}
    </select>
    <div class="group" role="group" aria-label="Network shows">
      <button aria-pressed={!onlyWrong} onclick={() => (onlyWrong = false)}>Everything</button>
      <button aria-pressed={onlyWrong} onclick={() => (onlyWrong = true)}>What went wrong</button>
    </div>
  {/snippet}
  <!-- It can be scrolled with the keys, so it has to be somewhere they can go. -->
  <!-- svelte-ignore a11y_no_noninteractive_tabindex -->
  <div class="scroll" tabindex="0" role="region" aria-label="Requests">
    {#if rows.length === 0}
      <p>{requests.length > 0 ? (typed || kind ? 'No request is like that.' : 'Nothing went wrong.') : 'The pages have asked for nothing yet.'}</p>
    {:else}
      <table>
        <thead>
          <tr><th scope="col">Request</th><th scope="col">Answer</th><th scope="col">Kind</th><th scope="col">Size</th><th scope="col">Took</th><th scope="col" class="when">When</th><th scope="col">Panes</th></tr>
        </thead>
        <tbody>
          {#each rows as row (row.id)}
            <tr class:wrong={row.wrong}>
              <th scope="row">
                <button aria-expanded={open === row.id} title={row.address} onclick={() => {
                  open = open === row.id ? undefined : row.id
                  headed = undefined
                }}>
                  {#if row.method !== 'GET'}<b>{row.method}</b>{/if}
                  {row.name}
                </button>
              </th>
              <td class="answer">{row.answer}</td>
              <td>{row.kind}</td>
              <td>{row.size}</td>
              <td>{row.took}</td>
              <td class="when"><i style:margin-inline-start="{row.from * 100}%" style:width="{Math.max(0, row.to - row.from) * 100}%"></i></td>
              <td>{by(row.by.map(({ pane }) => pane))}</td>
            </tr>
            {#if open === row.id}
              <tr class="more">
                <td colspan="7">
                  <p class="address">{row.address}</p>
                  {#each panes as pane (pane.id)}
                    {@const one = row.by.find((one) => one.pane === pane.id)}
                    <p class:wrong={one && wrong(one)}>
                      <button aria-label="Pick {nameOf(pane)}" title={nameOf(pane)} onclick={() => pick(pane.id)}>{pane.width}</button>
                      {#if one}
                        {answer(one)}{one.why ? `, ${one.why}` : ''}{one.size ? `, ${bytes(one.size)}` : ''}{one.cached ? ', cached' : ''}{one.took ? `, ${time(one.took)} from ${time(one.began)}` : ''}
                        <button class="show" aria-expanded={headed === pane.id} aria-label="Headers in {nameOf(pane)}" onclick={() => (headed = headed === pane.id ? undefined : pane.id)}>Headers</button>
                      {:else}
                        Didn't ask for it
                      {/if}
                    </p>
                    {#if one && headed === pane.id}<RequestHeaders request={row.id} pane={pane.id} stamp={requests} />{/if}
                  {/each}
                </td>
              </tr>
            {/if}
          {/each}
        </tbody>
      </table>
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

  .scroll > p {
    padding: 12px 20px;
  }

  table {
    width: 100%;
    border-spacing: 0;
    font: 400 12px/20px var(--code);
  }

  thead th {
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
    text-align: start;
    white-space: nowrap;
  }

  th:first-child {
    max-width: 320px;
    padding-inline-start: 20px;
  }

  tbody th button {
    max-width: 100%;
    min-height: 24px;
    padding: 0 4px;
    margin-inline-start: -4px;
    overflow: hidden;
    border-color: transparent;
    background: none;
    font: inherit;
    text-overflow: ellipsis;
  }

  .when {
    width: 30%;
  }

  i {
    display: block;
    min-width: 2px;
    height: 8px;
    background: var(--still);
  }

  .wrong .answer,
  p.wrong {
    color: var(--wrong);
  }

  .wrong i {
    background: var(--wrong);
  }

  .more td {
    padding: 4px 20px 12px;
    background: var(--warm);
    white-space: normal;
  }

  .address {
    margin-block-end: 4px;
    overflow-wrap: anywhere;
  }

  .more button {
    min-width: 48px;
    min-height: 24px;
    padding: 0 6px;
    margin-inline-end: 8px;
    font: inherit;
  }

  .more .show {
    margin-inline-start: 8px;
  }

  @container bench (max-width: 760px) {
    /* When it came is still there for one that is opened. */
    .when {
      display: none;
    }

    th:first-child {
      max-width: 180px;
    }
  }
</style>
