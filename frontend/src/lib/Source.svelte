<script lang="ts">
  import { untrack } from 'svelte'
  import { Service as Panes, type Pane, type Source } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
  import Bench, { type Tabs } from './Bench.svelte'
  import { newestOnly } from './input'
  import { reason } from './reason'
  import { compare, difference, linesOf } from './source'

  interface Props {
    /** The pane whose page it is, if there is one. */
    pane?: Pane
    /** Changes when its page is another, or has loaded. */
    at: string
    tabs: Tabs
    close: () => void
  }

  const { pane, at, tabs, close }: Props = $props()

  let source = $state.raw<Source>()
  let problem = $state('')
  const id = $derived(pane?.id)
  const look = newestOnly(async (of: number | undefined) => {
    if (!of) return void (source = undefined)
    try {
      const got = await Panes.Source(of)
      if (of === id) [source, problem] = [got, '']
    } catch (error) {
      if (of === id) [source, problem] = [undefined, reason(error)]
    }
  })
  $effect(() => {
    void at
    const of = id
    untrack(() => look(of))
  })

  const pairs = $derived(source ? compare(linesOf(source.sent), linesOf(source.now)) : [])
  let only = $state(false)

  interface Row {
    kind: string
    line?: number
    text: string
  }
  const NONE: Row = { kind: 'none', text: '' }
  const lists = $derived.by((): { name: string; rows: Row[] }[] => {
    if (only) return [{ name: 'What differs', rows: difference(pairs) }]
    return [
      { name: 'As it was sent', rows: pairs.map(({ sent, same }) => (sent ? { kind: same ? 'same' : 'gone', ...sent } : NONE)) },
      { name: 'As it is now', rows: pairs.map(({ now, same }) => (now ? { kind: same ? 'same' : 'new', ...now } : NONE)) },
    ]
  })

  // Only the lines in sight are drawn, because a page can have tens of thousands.
  const TALL = 20
  const SPARE = 10
  let top = $state(0)
  let room = $state(0)
  const from = $derived(Math.max(0, Math.floor(top / TALL) - SPARE))
  const to = $derived(Math.ceil((top + room) / TALL) + SPARE)
  const scrollers: (HTMLElement | undefined)[] = $state([])
  function scrolled(which: number) {
    top = scrollers[which]?.scrollTop ?? 0
    for (const other of scrollers) if (other && other.scrollTop !== top) other.scrollTop = top
  }

  let typed = $state('')
  const wanted = $derived(typed.trim().toLowerCase())
  const found = $derived(wanted ? lists[0].rows.flatMap((_, row) => (lists.some(({ rows }) => rows[row].text.toLowerCase().includes(wanted)) ? [row] : [])) : [])
  let which = $state(0)
  function go(to: number) {
    if (found.length === 0) return
    which = (to + found.length) % found.length
    const middle = Math.max(0, found[which] * TALL - room / 2)
    for (const scroller of scrollers) if (scroller) scroller.scrollTop = middle
  }
  $effect(() => {
    void found
    untrack(() => go(0))
  })
  function keys(event: KeyboardEvent) {
    if (event.key !== 'Enter' || event.isComposing) return
    event.preventDefault()
    go(which + (event.shiftKey ? -1 : 1))
  }

  /** A line in parts, every second of which is what was looked for. */
  function parts(text: string): string[] {
    if (!wanted) return [text]
    const all = []
    const low = text.toLowerCase()
    let at = 0
    for (let next = low.indexOf(wanted); next >= 0; next = low.indexOf(wanted, at)) {
      all.push(text.slice(at, next), text.slice(next, next + wanted.length))
      at = next + wanted.length
    }
    return [...all, text.slice(at)]
  }
</script>

<Bench title="Source" about={pane ? `The ${pane.width} pane` : ''} {tabs} {close}>
  {#snippet controls()}
    <input type="search" aria-label="Find in the source" placeholder="Find in the source" bind:value={typed} onkeydown={keys} autocomplete="off" spellcheck="false" />
    {#if wanted}<span class="count" role="status">{found.length > 0 ? `${which + 1} of ${found.length}` : 'Not there'}</span>{/if}
    <div class="group" role="group" aria-label="Source shows">
      <button aria-pressed={!only} onclick={() => (only = false)}>Side by side</button>
      <button aria-pressed={only} onclick={() => (only = true)}>What differs</button>
    </div>
    <button disabled={!pane} onclick={() => look(id)}>Read it again</button>
  {/snippet}
  {#if problem || !source}
    <p>{problem ? `${problem[0].toUpperCase()}${problem.slice(1)}.` : pane ? 'Reading the page.' : 'No page is open.'}</p>
  {:else if only && lists[0].rows.length === 0}
    <p>It is as it was sent.</p>
  {:else}
    {#if source.cut}<p>The page is too large to show all of it.</p>{/if}
    <div class="both">
      {#each lists as { name, rows }, list (name)}
        <div class="one">
          {#if !only}<h3>{name}</h3>{/if}
          <!-- It can be scrolled with the keys, so it has to be somewhere they can go. -->
          <!-- svelte-ignore a11y_no_noninteractive_tabindex -->
          <div class="scroll" role="region" aria-label={name} tabindex="0" bind:this={scrollers[list]} bind:clientHeight={room} onscroll={() => scrolled(list)}>
            <div class="all" style:height="{rows.length * TALL}px" style:padding-block-start="{from * TALL}px" style:min-width="{rows.reduce((most, { text }) => Math.max(most, text.length), 0) + 8}ch">
              {#each rows.slice(from, to) as { kind, line, text }, i (from + i)}
                <div class="row {kind}" class:here={found[which] === from + i}>
                  <span class="line">{line || ''}</span><span class="sign">{kind === 'gone' ? '−' : kind === 'new' ? '+' : ''}</span><code>{#each parts(text) as part, at (at)}{#if at % 2}<mark>{part}</mark>{:else}{part}{/if}{/each}</code>
                </div>
              {/each}
            </div>
          </div>
        </div>
      {/each}
    </div>
  {/if}
</Bench>

<style>
  p {
    padding: 12px 20px;
  }

  .count {
    flex: none;
    min-width: 64px;
    font-size: var(--small);
  }

  .both {
    display: grid;
    flex: 1;
    grid-auto-columns: minmax(0, 1fr);
    grid-auto-flow: column;
    min-height: 0;
    background: var(--paper);
  }

  .one {
    display: flex;
    flex-direction: column;
    min-width: 0;
    min-height: 0;
  }

  .one + .one {
    border-inline-start: 1px solid var(--line);
  }

  h3 {
    flex: none;
    padding: 4px 20px;
    border-block-end: 1px solid var(--line);
    color: var(--quiet);
    font: 500 var(--small)/20px var(--reading);
  }

  .scroll {
    flex: 1;
    min-height: 0;
    overflow: auto;
    user-select: text;
  }

  .scroll:focus-visible {
    outline-offset: -2px;
  }

  .all {
    box-sizing: border-box;
    font: 400 12px/20px var(--code);
  }

  .row {
    display: flex;
    height: 20px;
    white-space: pre;
  }

  .line {
    flex: none;
    width: 5ch;
    padding-inline-end: 1ch;
    color: var(--quiet);
    text-align: end;
    user-select: none;
  }

  .sign {
    flex: none;
    width: 2ch;
    user-select: none;
  }

  code {
    font: inherit;
  }

  .gone {
    background: color-mix(in srgb, var(--wrong) 12%, transparent);
  }

  .new {
    background: color-mix(in srgb, var(--still) 14%, transparent);
  }

  .none {
    background: var(--deep);
  }

  .left {
    color: var(--quiet);
  }

  .here {
    outline: 1px solid var(--accent);
    outline-offset: -1px;
  }

  mark {
    background: var(--accent);
    color: var(--on-accent);
  }

  @container bench (max-width: 760px) {
    .both {
      grid-auto-flow: row;
      grid-auto-rows: minmax(0, 1fr);
    }
  }
</style>
