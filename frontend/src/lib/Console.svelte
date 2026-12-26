<script lang="ts">
  import { Service as Panes, type Line, type Pane } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
  import Bench, { type Tabs } from './Bench.svelte'
  import { nameOf } from './devices'
  import { has } from './narrow'

  interface Props {
    panes: Pane[]
    /** The pane that has the canvas to itself, if one has. A script is only run in that. */
    focus?: number
    lines: Line[]
    /** The pane whose lines are shown, or nothing for those of every pane. */
    only: number | undefined
    tabs: Tabs
    pick: (id: number) => void
    attempt: (work: Promise<unknown>) => void
    close: () => void
  }

  let { panes, focus, lines, only = $bindable(), tabs, pick, attempt, close }: Props = $props()

  const KINDS: Record<string, string> = { error: 'Error', warning: 'Warning', log: 'Log', run: 'Run', answer: 'Answer' }

  const SHOWS = { '': 'Everything', error: 'Errors', warning: 'Warnings', log: 'Logs', run: 'What was run' }
  let kind = $state<keyof typeof SHOWS>('')
  let typed = $state('')
  const of = $derived(panes.some(({ id }) => id === only) ? only : undefined)
  const shown = $derived(lines.filter((line) => (!kind || line.kind === kind || (kind === 'run' && line.kind === 'answer')) && has(typed, line.text, line.where) && (!of || line.said?.some(({ pane }) => pane === of))))

  /** Who said a line: every pane, if they all did and as often, or each by its width. */
  function by({ said }: Line) {
    const all = said ?? []
    const often = (times: number) => (times > 1 ? ` ×${times}` : '')
    if (all.length > 1 && all.length === panes.length && all.every(({ times }) => times === all[0].times)) return [{ id: 0, name: `Every pane${often(all[0].times)}`, title: '' }]
    return panes.flatMap((pane) => {
      const found = all.find((one) => one.pane === pane.id)
      return found ? [{ id: pane.id, name: `${pane.width}${often(found.times)}`, title: nameOf(pane) }] : []
    })
  }

  // The newest is in sight, unless someone has scrolled up to read.
  let list: HTMLElement | undefined
  let tall = $state(0)
  let reading = false
  const look = () => {
    if (list) reading = list.scrollHeight - list.scrollTop - list.clientHeight > 24
  }
  $effect.pre(() => {
    void shown
    look() // The browser says that it was scrolled a little later, and that may be too late.
  })
  $effect(() => {
    void [shown, tall]
    if (!reading) list?.scrollTo(0, list.scrollHeight)
  })

  let script = $state('')
  const been: string[] = []
  let at = 0
  function run(event: SubmitEvent) {
    event.preventDefault()
    if (!script.trim()) return
    if (been.at(-1) !== script) been.push(script)
    at = been.length
    list?.scrollTo(0, list.scrollHeight)
    attempt(Panes.Run(script))
    script = ''
  }

  // The arrows go through what was run before.
  function keys(event: KeyboardEvent) {
    const step = { ArrowUp: -1, ArrowDown: 1 }[event.key]
    if (!step || event.isComposing) return
    event.preventDefault()
    at = Math.min(been.length, Math.max(0, at + step))
    script = been[at] ?? ''
  }
</script>

<Bench title="Console" about="Every pane, since its page was loaded" {tabs} {close}>
  {#snippet controls()}
    <input type="search" aria-label="Find a line" placeholder="Find a line" bind:value={typed} autocomplete="off" spellcheck="false" />
    <select aria-label="Lines of" bind:value={() => of, (id) => (only = id)}>
      <option value={undefined}>Every pane</option>
      {#each panes as pane (pane.id)}<option value={pane.id}>{nameOf(pane)}</option>{/each}
    </select>
    <select aria-label="Console shows" bind:value={kind}>
      {#each Object.entries(SHOWS) as [value, name] (value)}<option {value}>{name}</option>{/each}
    </select>
    <button disabled={lines.length === 0} onclick={() => attempt(Panes.ClearConsole())}>Clear</button>
  {/snippet}
  <!-- It can be scrolled with the keys, so it has to be somewhere they can go. -->
  <!-- svelte-ignore a11y_no_noninteractive_tabindex -->
  <div class="lines" role="log" aria-label="What the pages say" tabindex="0" bind:this={list} bind:clientHeight={tall} onscroll={look}>
    {#each shown as line (line.id)}
      <div class="line {line.kind}">
        <span class="kind">{KINDS[line.kind] ?? line.kind}</span>
        <span class="text">{line.text}</span>
        {#if line.where}<span class="where" title={line.address}>{line.where}</span>{/if}
        <span class="by">
          {#each by(line) as { id, name, title } (id)}
            {#if id}<button aria-label="Pick {title}" {title} onclick={() => pick(id)}>{name}</button>{:else}<span>{name}</span>{/if}
          {/each}
        </span>
      </div>
    {:else}
      <p>{lines.length === 0 ? 'The pages have said nothing yet.' : kind === 'error' && !typed ? 'No errors.' : typed || kind ? 'No line is like that.' : 'This page has said nothing yet.'}</p>
    {/each}
  </div>
  <form onsubmit={run}>
    <input data-stop aria-label="Script" placeholder="document.title" bind:value={script} onkeydown={keys} autocomplete="off" autocapitalize="off" spellcheck="false" />
    <button disabled={panes.length === 0}>{focus ? 'Run in this pane' : 'Run in every pane'}</button>
  </form>
</Bench>

<style>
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
    display: flex;
    gap: 12px;
    align-items: baseline;
    padding: 4px 20px;
    border-block-end: 1px solid var(--line);
    font: 400 14px/20px var(--code);
  }

  .kind {
    flex: 0 0 64px;
    color: var(--quiet);
    font: 500 var(--small)/20px var(--reading);
  }

  .text {
    flex: 1;
    min-width: 0;
    white-space: pre-wrap;
    overflow-wrap: anywhere;
  }

  .where {
    max-width: 24ch;
    overflow: hidden;
    color: var(--quiet);
    font-size: 12px;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .error .kind,
  .error .text {
    color: var(--wrong);
  }

  .warning .kind {
    color: var(--waiting);
  }

  .run .text,
  .answer .text {
    color: var(--still);
  }

  .by {
    display: flex;
    flex-wrap: wrap;
    gap: 4px;
    justify-content: end;
    max-width: 40%;
    font: 400 12px/22px var(--code);
    user-select: none;
  }

  .by > span,
  .by > button {
    min-height: 24px;
    padding: 0 6px;
    border: var(--stroke) solid var(--edge);
    border-radius: var(--corner);
    background: none;
    color: var(--quiet);
    font: inherit;
  }

  .by > span {
    box-sizing: border-box;
  }

  .by > button:hover {
    color: var(--ink);
  }

  p {
    padding: 12px 20px;
    color: var(--quiet);
  }

  form {
    display: flex;
    flex: none;
    gap: 8px;
    padding: 8px 20px;
    border-block-start: 1px solid var(--line);
  }

  form input:not([type='checkbox']) {
    flex: 1;
    min-width: 0;
    font: 400 14px/20px var(--code);
  }

  form button {
    min-height: 36px;
  }

  @container bench (max-width: 760px) {
    .line {
      flex-wrap: wrap;
      gap: 0 12px;
    }

    .text {
      flex-basis: calc(100% - 76px);
    }

    .where {
      flex: 1;
      max-width: none;
      margin-inline-start: 76px;
    }

    .by {
      max-width: 100%;
      margin-inline-start: auto;
    }
  }
</style>
