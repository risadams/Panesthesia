<script lang="ts">
  import { Clipboard } from '@wailsio/runtime'
  import { Service as Panes, type Line, type Pane } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
  import Bench, { type Tabs } from './Bench.svelte'
  import { read, type Colour } from './colour'
  import Coloured from './Coloured.svelte'
  import { nameOf } from './devices'
  import Icon from './Icon.svelte'
  import { dressed, setWay, ways, type Way } from './logging.svelte'
  import { has } from './narrow'
  import ScriptField from './ScriptField.svelte'
  import Tabled from './Tabled.svelte'
  import { isDark, look as worn } from './theme.svelte'
  import { grouped, opens, piecesOf, type One, type Piece } from './values'
  import Within from './Within.svelte'
  import Worth from './Worth.svelte'

  interface Props {
    panes: Pane[]
    /** The pane that has the canvas to itself, if one has. A script is only run in that. */
    focus?: number
    lines: Line[]
    /** The pane whose lines are shown, or nothing for those of every pane. */
    only: number | undefined
    tabs: Tabs
    pick: (id: number) => void
    /** Picks an element that a page put in the console. */
    pickLogged: (held: number) => void
    attempt: (work: Promise<unknown>) => void
    close: () => void
  }

  let { panes, focus, lines, only = $bindable(), tabs, pick, pickLogged, attempt, close }: Props = $props()

  const SPACE = ' '
  const KINDS: Record<string, string> = { error: 'Error', warning: 'Warning', log: 'Log', run: 'You ran', answer: 'It came to', loaded: 'Loaded' }
  const SHOWS = { '': 'All', error: 'Errors', warning: 'Warnings', log: 'Logs', run: 'Scripts' }
  const WAYS: Record<Way, string> = { keep: 'Keep the lines when a page loads again', times: 'Show the time of each line', ahead: 'Show an answer while I type' }

  let kind = $state<keyof typeof SHOWS>('')
  let typed = $state('')
  const of = $derived(panes.some(({ id }) => id === only) ? only : undefined)
  const mine = $derived(of ? lines.filter(({ said }) => said?.some(({ pane }) => pane === of)) : lines)
  const counts = $derived(Object.fromEntries(Object.keys(SHOWS).map((name) => [name, mine.filter((line) => (name ? line.kind === name : line.kind !== 'loaded')).length])))
  const plain = $derived(!kind && !typed.trim())

  // What was opened or closed by hand. The rest is as the page wants it.
  const turned = $state<Record<number, boolean>>({})
  const open = (line: Line) => turned[line.id] ?? (line.group === 'open' || line.given?.[0]?.kind === 'table' || (line.kind === 'log' && (line.calls?.length ?? 0) > 0))
  const shown = $derived(
    plain
      ? grouped(mine, open)
      : mine
          .filter((line) => (!kind || line.kind === kind || (kind === 'run' && line.kind === 'answer')) && has(typed, line.text, line.where, ...(line.said ?? []).map(({ text }) => text)))
          .map((line) => ({ line, deep: 0, inside: 0 })),
  )

  /** Who said a line, if that isn't every pane, and how often. */
  function by({ said }: Line) {
    const all = said ?? []
    const often = (times: number) => (times > 1 ? `×${times}` : '')
    if (all.length === panes.length && all.every(({ times }) => times === all[0].times)) return { panes: [], times: often(all[0]?.times ?? 0) }
    return {
      panes: panes.flatMap((pane) => {
        const found = all.find((one) => one.pane === pane.id)
        return found ? [{ id: pane.id, name: `${pane.width} ${often(found.times)}`.trim(), title: nameOf(pane) }] : []
      }),
      times: '',
    }
  }

  // The newest is in sight, unless someone has scrolled up to read.
  let list = $state<HTMLElement>()
  let tall = $state(0)
  let reading = false
  const look = () => {
    if (list) reading = list.scrollHeight - list.scrollTop - list.clientHeight > 24
  }
  let newest = 0
  $effect.pre(() => {
    void lines
    look() // The browser says that it was scrolled a little later, and that may be too late.
  })
  $effect(() => {
    void [shown, tall]
    // One that is opened stays where it is.
    const last = lines.at(-1)?.id ?? 0
    if (!reading || last < newest) list?.scrollTo(0, list.scrollHeight)
    newest = last
  })

  // A page's own colours are for its paper, and not for this.
  const grounds = $derived.by((): [Colour, Colour] | undefined => {
    void [worn(), isDark()]
    if (!list || worn() === 'contrast') return undefined
    const { backgroundColor, color } = getComputedStyle(list)
    const [paper, ink] = [read(backgroundColor), read(color)]
    return paper && ink ? [paper, ink] : undefined
  })
  const style = (css: string) => (css && grounds ? dressed(css, ...grounds) : undefined)

  const boxes = (pieces: Piece[]) => pieces.filter(({ ones }) => ones.some(opens))
  const elements = (pieces: Piece[]) => pieces.flatMap(({ ones }) => (ones[0]?.value?.kind === 'element' && ones[0].held ? [ones[0].held] : []))
  const clock = (time: number) => {
    const at = new Date(time)
    return `${at.toTimeString().slice(0, 8)}.${String(at.getMilliseconds()).padStart(3, '0')}`
  }

  let done = $state('')
  /** Copies a value: once if every pane has the same, and otherwise each under its size. */
  async function copy(ones: One[]) {
    done = ''
    const all = await Promise.all(ones.filter(({ held }) => held).map(async ({ pane, held }) => ({ pane, text: await Panes.InWords(held) })))
    const one = all.every(({ text }) => text === all[0].text)
    await Clipboard.SetText(one ? all[0].text : all.map(({ pane, text }) => `${panes.find(({ id }) => id === pane)?.width ?? ''}:\n${text}`).join('\n\n'))
    done = 'Copied.'
  }

  function run(script: string) {
    reading = false
    list?.scrollTo(0, list.scrollHeight)
    attempt(Panes.Run(script))
  }

  function set(way: Way, on: boolean) {
    setWay(way, on)
    if (way === 'keep') attempt(Panes.KeepLines(on))
  }

  let choosing = $state(false)
  let menu = $state<HTMLElement>()
  function leave(event: Event) {
    if (event.target instanceof Node && !menu?.contains(event.target)) choosing = false
  }
  function escape(event: KeyboardEvent) {
    if (event.key !== 'Escape' || !choosing) return
    choosing = false
    // Not every browser gives the keys to a box that is pressed.
    if (document.activeElement === document.body || menu?.contains(document.activeElement)) menu?.querySelector('button')?.focus()
  }
  const all = $state<Record<number, boolean>>({}) // Whose calls in libraries show too.
</script>

<svelte:window onpointerdown={leave} onkeydown={escape} />

<Bench title="Console" about={ways.keep ? 'Every pane, with what earlier pages said' : 'Every pane, since its page was loaded'} {tabs} {close}>
  <div class="bar">
    <div class="group" role="group" aria-label="Console shows">
      {#each Object.entries(SHOWS) as [value, name] (value)}
        <button aria-pressed={kind === value} onclick={() => (kind = value as typeof kind)}>{name} <span class="count">{counts[value]}</span></button>
      {/each}
    </div>
    <input type="search" aria-label="Find a line" placeholder="Find a line" bind:value={typed} autocomplete="off" spellcheck="false" />
    <span class="room"></span>
    <select aria-label="Lines of" bind:value={() => of, (id) => (only = id)}>
      <option value={undefined}>Every pane</option>
      {#each panes as pane (pane.id)}<option value={pane.id}>{nameOf(pane)}</option>{/each}
    </select>
    <button disabled={lines.length === 0} onclick={() => attempt(Panes.ClearConsole())}>Clear</button>
    <div class="ways" bind:this={menu}>
      <button class="icon" aria-label="How the console works" title="How the console works" aria-expanded={choosing} onclick={() => (choosing = !choosing)}><Icon name="settings" /></button>
      {#if choosing}
        <div class="choices" role="group" aria-label="How the console works">
          {#each Object.entries(WAYS) as [way, name] (way)}
            <label><input type="checkbox" bind:checked={() => ways[way as Way], (on) => set(way as Way, on)} /> {name}</label>
          {/each}
        </div>
      {/if}
    </div>
  </div>
  <!-- It can be scrolled with the keys, so it has to be somewhere they can go. -->
  <!-- svelte-ignore a11y_no_noninteractive_tabindex -->
  <div class="lines" role="log" aria-label="What the pages say" tabindex="0" bind:this={list} bind:clientHeight={tall} onscroll={look}>
    {#each shown as { line, deep, inside } (line.id)}
      {@const pieces = piecesOf(line, of ? [of] : panes.map(({ id }) => id))}
      {@const tabled = pieces[0]?.ones[0]?.value?.kind === 'table' ? pieces[0].ones : undefined}
      {@const held = tabled ? [] : boxes(pieces)}
      {@const calls = line.calls ?? []}
      {@const can = !!tabled || held.length > 0 || calls.length > 0 || (plain && line.group !== '')}
      {@const opened = can && open(line)}
      {@const who = by(line)}
      <div class="line {line.kind}" class:named={line.group}>
        <div class="head" style:padding-inline-start="{16 + deep * 20}px">
          <span class="kind" title={KINDS[line.kind]}>
            <span class="unseen">{KINDS[line.kind] ?? line.kind}</span>
            <svg width="16" height="16" viewBox="0 0 16 16" fill="none" stroke-width="1.8" aria-hidden="true">
              {#if line.kind === 'error'}<circle cx="8" cy="8" r="7" fill="var(--wrong)" /><path d="M5.4 5.4l5.2 5.2M10.6 5.4l-5.2 5.2" stroke="var(--paper)" />
              {:else if line.kind === 'warning'}<path d="M8 1.2L15.4 14.6H.6z" fill="var(--waiting)" /><path d="M8 6v4.2M8 11.6v1.5" stroke="var(--paper)" />
              {:else if line.kind === 'run'}<path d="M5.5 3.5L10 8l-4.5 4.5" stroke="var(--quiet)" />
              {:else if line.kind === 'answer'}<path d="M13 8H4M7.5 4.5L4 8l3.5 3.5" stroke="var(--still)" />{/if}
            </svg>
          </span>
          {#if ways.times}<time>{clock(line.time)}</time>{/if}
          {#if can}
            <button class="twist" aria-label="{opened ? 'Close' : 'Open'} {line.text.slice(0, 80)}" aria-expanded={opened} aria-controls={opened && !line.group ? `in-${line.id}` : undefined} onclick={() => (turned[line.id] = !opened)}><Icon name="fold" size={12} /></button>
          {:else if line.kind !== 'run' && line.kind !== 'answer'}<span class="twist"></span>{/if}
          <span class="text"
            >{#if line.kind === 'run'}<Coloured text={line.text} />{:else if tabled}<span class="quiet">A table</span>{:else}{#each pieces as { words, ones }, i (i)}{#if words}<span style={style(words.style)}>{words.text}</span>{:else}<Worth {ones} {panes} />{/if}{/each}{/if}{#if line.group && !opened && inside}{SPACE}<span class="quiet">{inside === 1 ? '1 line' : `${inside} lines`}</span>{/if}</span
          >
          <span class="side">
            {#each elements(pieces).slice(0, 1) as element (element)}<button class="less" onclick={() => pickLogged(element)}>Pick it in every pane</button>{/each}
            {#if held.length && opened}<button class="less" onclick={() => attempt(copy(held[0].ones))}>Copy</button>{/if}
            {#if line.where}<span class="where" title={line.address}>{line.where}</span>{/if}
            {#each who.panes as { id, name, title } (id)}<button class="by" aria-label="Pick {title}" {title} onclick={() => pick(id)}>{name}</button>{/each}
            {#if who.times}<span class="times">{who.times}</span>{/if}
          </span>
        </div>
        {#if opened && (tabled || held.length || calls.length)}
          <div class="inside" id="in-{line.id}" class:wide={tabled} style:padding-inline-start="{tabled ? deep * 20 : 40 + deep * 20}px">
            {#if tabled}<Tabled ones={tabled} {panes} />{/if}
            {#each held as piece, i (i)}
              {#if held.length > 1}<div class="which"><Worth ones={piece.ones} {panes} /></div>{/if}
              <Within ones={piece.ones} {panes} {pickLogged} />
            {/each}
            {#if calls.length}
              {@const own = calls.filter(({ library }) => !library)}
              {@const less = own.length > 0 && own.length < calls.length}
              <ol>
                {#each less && !all[line.id] ? own : calls as call, i (i)}
                  <li><span class="quiet">at</span> {call.name || '(no name)'} <span class="quiet" title={call.address}>{call.where}</span></li>
                {/each}
              </ol>
              {#if less}
                {@const others = calls.filter(({ library }) => library)}
                {@const files = [...new Set(others.map(({ where }) => where.replace(/:\d+$/, '')))]}
                <button class="less" onclick={() => (all[line.id] = !all[line.id])}>{all[line.id] ? 'Hide' : 'Show'} {others.length} {all[line.id] ? '' : 'more, '}from {files.length > 1 ? `${files.length} libraries` : files[0]}</button>
              {/if}
            {/if}
          </div>
        {/if}
      </div>
    {:else}
      <p>{lines.length === 0 ? 'The pages have said nothing yet.' : kind === 'error' && !typed ? 'No errors.' : typed || kind ? 'No line is like that.' : 'This page has said nothing yet.'}</p>
    {/each}
  </div>
  <ScriptField {panes} {focus} {run} />
  <span class="unseen" role="status">{done}</span>
</Bench>

<style>
  .bar {
    position: relative;
    display: flex;
    flex: none;
    flex-wrap: wrap;
    gap: 8px;
    align-items: center;
    padding: 6px 20px;
    border-block-end: 1px solid var(--line);
    background: var(--warm);
  }

  .bar input[type='search'] {
    flex: 0 1 220px;
    min-width: 100px;
  }

  .bar select {
    min-width: 88px;
    max-width: 200px;
  }

  .room {
    flex: 1 0 0;
  }

  .count {
    font: 400 12px/20px var(--code);
    opacity: 0.85;
  }

  .ways {
    position: relative;
  }

  .choices {
    position: absolute;
    z-index: 3;
    inset-block-start: calc(100% + 6px);
    inset-inline-end: 0;
    width: max-content;
    max-width: 80cqw;
    padding: 8px 14px;
    border: var(--stroke) solid var(--edge);
    border-radius: var(--corner-large);
    background: var(--paper);
    box-shadow: 0 10px 36px #0004;
  }

  .choices label {
    display: flex;
    gap: 10px;
    align-items: center;
    min-height: 32px;
  }

  .lines {
    flex: 1;
    min-height: 0;
    overflow: auto;
    background: var(--paper);
    user-select: text;
  }

  .lines:focus-visible {
    outline-offset: -2px;
  }

  .line {
    border-block-end: 1px solid var(--line);
    font: 400 14px/22px var(--code);
    font-variant-ligatures: none; /* What was written is what is seen. */
  }

  .head {
    display: flex;
    gap: 8px;
    align-items: flex-start;
    padding: 4px 20px 4px 16px;
  }

  .error {
    background: color-mix(in srgb, var(--wrong) 5%, var(--paper));
  }

  .warning {
    background: color-mix(in srgb, var(--waiting) 5%, var(--paper));
  }

  .run {
    border-block-end-color: transparent;
  }

  .loaded {
    color: var(--quiet);
    font-size: 12px;
    text-align: center;
  }

  .kind {
    display: grid;
    flex: none;
    place-items: center;
    height: 22px;
    user-select: none;
  }

  time {
    flex: none;
    color: var(--quiet);
    font-size: 12px;
  }

  .text {
    flex: 1;
    min-width: 0;
    white-space: pre-wrap;
    overflow-wrap: anywhere;
  }

  .named .text {
    font-weight: 700;
  }

  .error .text {
    color: var(--wrong);
  }

  .quiet {
    color: var(--quiet);
    font-weight: 400;
  }

  .side {
    display: flex;
    flex-wrap: wrap;
    gap: 4px 8px;
    align-items: center;
    justify-content: end;
    max-width: 45%;
    min-height: 22px;
    user-select: none;
  }

  .where {
    max-width: 24ch;
    overflow: hidden;
    color: var(--quiet);
    font-size: 12px;
    text-overflow: ellipsis;
    white-space: nowrap;
    user-select: text;
  }

  .times {
    color: var(--quiet);
    font-size: 12px;
  }

  .by {
    min-height: 24px;
    padding: 0 6px;
    background: none;
    color: var(--quiet);
    font: 400 12px/22px var(--code);
  }

  .by:hover {
    color: var(--ink);
  }

  .inside {
    padding: 0 20px 8px;
  }

  .inside.wide {
    padding: 0;
  }

  .which {
    padding-block: 4px 2px;
    border-block-end: 1px solid var(--line);
  }

  ol {
    margin: 0;
    padding: 0 0 0 30px;
    list-style: none;
  }

  ol + .less {
    margin-inline-start: 24px;
  }

  .lines :global(.twist) {
    display: grid;
    flex: none;
    place-items: center;
    width: 24px;
    min-height: 24px;
    padding: 0;
    border: 0;
    background: none;
    color: var(--quiet);
  }

  .lines :global(button.twist:hover) {
    background: var(--deep);
    color: var(--ink);
  }

  .lines :global(span.twist) {
    min-height: 0;
  }

  .lines :global(.twist[aria-expanded='false'] svg) {
    rotate: -90deg;
  }

  .lines :global(.less) {
    min-height: 24px;
    padding: 0 6px;
    border-color: transparent;
    background: none;
    color: var(--still);
    font: 500 13px/20px var(--reading);
  }

  .lines :global(.less:hover) {
    background: var(--deep);
    text-decoration: underline;
  }

  p {
    padding: 12px 20px;
    color: var(--quiet);
  }

  .unseen {
    position: absolute;
    clip-path: inset(50%);
  }

  @container bench (max-width: 760px) {
    .head {
      flex-wrap: wrap;
    }

    .text {
      flex-basis: 58%;
    }

    .side {
      max-width: 100%;
      margin-inline-start: auto;
    }

    .count {
      display: none;
    }

    .group button {
      padding: 0 8px;
    }
  }
</style>
