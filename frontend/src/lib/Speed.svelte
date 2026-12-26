<script lang="ts">
  import { Events } from '@wailsio/runtime'
  import { Service as Panes, type Pane, type Part, type Request, type Speed } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
  import Bench, { type Tabs } from './Bench.svelte'
  import { nameOf, slowedBy } from './devices'
  import { newestOnly } from './input'
  import { bytes, sumOf, time } from './network'

  interface Props {
    panes: Pane[]
    tabs: Tabs
    pick: (id: number) => void
    /** Outlines an element of a pane's page, and brings it into sight. */
    show: (pane: number, layer: number) => void
    close: () => void
  }

  const { panes, tabs, pick, show, close }: Props = $props()

  let speeds = $state.raw<Speed[]>([])
  let requests = $state.raw<Request[]>([])
  const look = newestOnly(async () => {
    ;[speeds, requests] = [(await Panes.Speeds()) ?? [], (await Panes.Requests()) ?? []]
  })
  $effect(() => {
    look(undefined)
    // Some of it comes after the last request, and nothing says when.
    const again = setInterval(() => look(undefined), 2000)
    const off = Events.On('fetched', () => look(undefined))
    return () => {
      clearInterval(again)
      off()
    }
  })

  const shown = $derived(panes.flatMap((pane) => speeds.filter((speed) => speed.pane === pane.id).map((speed) => ({ pane, speed, sum: sumOf(requests, pane.id) }))))
  type One = (typeof shown)[number]
  const at = (ms: number) => (ms > 0 ? time(ms) : '')
  const slowed = $derived(shown.some(({ pane }) => slowedBy(pane)))
  const ROWS: { name: string; about: string; of: (one: One) => string; parts?: (one: One) => Part[]; poor?: (one: One) => boolean }[] = $derived([
    ...(slowed ? [{ name: 'Slowed to', about: 'What the pane is set to run on. It counts from the next load', of: ({ pane }: One) => slowedBy(pane) }] : []),
    { name: 'First byte', about: 'The answer to the page itself began', of: ({ speed }) => at(speed.answer) },
    { name: 'First text', about: 'The first text or picture showed (FCP)', of: ({ speed }) => at(speed.first) },
    { name: 'Largest item', about: 'The largest text or picture showed (LCP), unless the page was pressed before', of: ({ speed }) => at(speed.largest), parts: ({ speed }) => [speed.big] },
    { name: 'Loaded', about: 'Everything the page began with was there', of: ({ speed }) => at(speed.loaded) },
    { name: 'Page jumps', about: 'How much the page moved by itself (CLS). 0.1 or less is good', of: ({ speed }) => (speed.answer > 0 ? speed.jumps.toFixed(2) : ''), parts: ({ speed }) => speed.jumped ?? [], poor: ({ speed }) => speed.jumps > 0.1 },
    { name: 'Answer to a press', about: 'The longest wait until a press or a key showed (INP). 200 ms or less is good', of: ({ speed }) => at(speed.press) || 'Press something', poor: ({ speed }) => speed.press > 200 },
    { name: 'Requests', about: 'What the page and its scripts asked for', of: ({ sum }) => String(sum.requests) },
    { name: 'Size', about: 'What came over the network for it', of: ({ sum }) => (sum.size > 0 ? bytes(sum.size) : '') },
  ])
</script>

<Bench title="Speed" about="The panes load at the same time, so compare them and don't quote them" {tabs} {close}>
  <!-- svelte-ignore a11y_no_noninteractive_tabindex -->
  <div class="scroll" tabindex="0" role="region" aria-label="How fast the page was">
    {#if shown.length === 0}
      <p>No page is open.</p>
    {:else}
      <table>
        <thead>
          <tr>
            <td></td>
            {#each shown as { pane } (pane.id)}<th scope="col"><button aria-label="Pick {nameOf(pane)}" title={nameOf(pane)} onclick={() => pick(pane.id)}>{pane.width}</button></th>{/each}
          </tr>
        </thead>
        <tbody>
          {#each ROWS as { name, about, of, parts, poor } (name)}
            <tr>
              <th scope="row">{name}<small>{about}</small></th>
              {#each shown as one (one.pane.id)}
                <td class:poor={poor?.(one)}>
                  {of(one) || '–'}
                  {#each (parts?.(one) ?? []).filter(({ layer }) => layer > 0) as { layer, name: element } (layer)}
                    <button class="part" title="Outline it in the panes" onclick={() => show(one.pane.id, layer)}>{element}</button>
                  {/each}
                </td>{/each}
            </tr>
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
    padding-block-end: 8px;
    overflow: auto;
    background: var(--paper);
    user-select: text;
  }

  .scroll:focus-visible {
    outline-offset: -2px;
  }

  p {
    padding: 12px 20px;
  }

  table {
    border-spacing: 0;
  }

  th,
  td {
    padding: 6px 20px;
    border-block-end: 1px solid var(--line);
    text-align: start;
    white-space: nowrap;
  }

  td {
    font: 400 14px/20px var(--code);
  }

  tbody th {
    font: 500 var(--text)/20px var(--reading);
  }

  small {
    margin-inline-start: 12px;
    color: var(--quiet);
    font-size: var(--small);
    font-weight: 400;
  }

  thead button {
    min-width: 56px;
    min-height: 24px;
    padding: 0 6px;
    font: 400 12px/20px var(--code);
  }

  .part {
    display: block;
    max-width: 160px;
    min-height: 24px;
    padding: 0 6px;
    margin-block-start: 4px;
    overflow: hidden;
    font: 400 12px/20px var(--code);
    text-overflow: ellipsis;
  }

  td,
  tbody th {
    vertical-align: top;
  }

  .poor {
    color: var(--waiting);
  }

  @container bench (max-width: 760px) {
    th,
    td {
      padding-inline: 12px;
    }

    th:first-child {
      min-width: 180px;
      padding-inline-start: 20px;
      white-space: normal;
    }

    small {
      display: block;
      margin-inline-start: 0;
    }
  }
</style>
