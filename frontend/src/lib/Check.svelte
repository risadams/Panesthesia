<!-- What the page gets wrong, in which panes, and where. -->
<script lang="ts">
  import { Clipboard, Events } from '@wailsio/runtime'
  import { untrack } from 'svelte'
  import { Service as Panes, type Checked, type Followed, type Leading, type Pane } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
  import Bench, { type Tabs } from './Bench.svelte'
  import { brief, brokenLinks, faults, toFollow, unknowns, verdict, type Fault } from './check'
  import { nameOf } from './devices'
  import { newestOnly } from './input'
  import { allAsMarkdown, oneAsMarkdown } from './report'
  import View, { type Seen } from './View.svelte'

  interface Props extends Seen {
    part: 'Found' | 'View' | 'Outline'
    /** The panes that are awake. */
    panes: Pane[]
    /** The one whose headings are listed. */
    pane?: Pane
    /** Changes whenever a page comes or has loaded. */
    at: string
    tabs: Tabs
    /** Where a pane is. */
    address: (pane: number) => string
    /** Picks an element, and has every pane scroll to it. */
    show: (pane: number, layer: number) => void
    say: (what: string) => void
    /** Says so if it fails. */
    attempt: (work: Promise<unknown>) => void
    close: () => void
  }

  const { part, panes, pane, at, tabs, address, show, say, attempt, close, ...seen }: Props = $props()

  // A page that never holds still is looked at this often at most.
  const REST = 1500

  const ABOUT = {
    Found: 'What the page gets wrong, as far as can be told without a person',
    View: 'How the pages look, and to whom. They are not changed by it',
    Outline: 'The headings of the page, and where its links lead',
  }

  let looked = $state.raw<Checked[]>()
  // Some of the panes may sleep by now.
  const awake = <T extends { pane: number }>(those: T[]) => those.filter((one) => panes.some(({ id }) => id === one.pane))
  const all = $derived(looked && awake(looked))
  let led = $state.raw<Leading[]>([])
  const leading = $derived(awake(led))
  // What came of following the links, by their address. Another page has others.
  let answers = $state.raw<ReadonlyMap<string, Followed>>(new Map())
  const found = $derived([...brokenLinks(leading, answers), ...faults(all ?? [])])
  const widthOf = (id: number) => panes.find((one) => one.id === id)?.width ?? 0
  const unknown = $derived(unknowns(all ?? [], widthOf))
  const headings = $derived(all?.find((one) => one.pane === pane?.id)?.headings ?? [])

  let looking = $state(false)
  let hasLooked: () => void
  const first = new Promise<void>((done) => (hasLooked = done))
  const look = newestOnly(async () => {
    looking = true
    looked = (await Panes.Check().catch(() => undefined)) ?? looked ?? []
    led = (await Panes.Links().catch(() => undefined)) ?? led
    looking = false
    hasLooked()
    await new Promise((done) => setTimeout(done, REST))
  })
  const sizes = $derived(panes.map(({ id, width, height, scheme, touch }) => [id, width, height, scheme, touch].join()).join(' '))
  $effect(() => {
    void [at, sizes, seen.strict, seen.strained]
    untrack(() => look(undefined))
  })
  $effect(() => Events.On('grown', () => look(undefined)))

  const places = $derived(toFollow(leading))
  const answered = $derived(places.flatMap((address) => (answers.has(address) ? [{ address, answer: answers.get(address)! }] : [])))
  const unsure = $derived(answered.filter(({ answer }) => verdict(answer) === 'unsure'))
  const working = $derived(answered.filter(({ answer }) => verdict(answer) === 'works').length)

  // Links are only followed when that is asked for, a few at a time, and each place once.
  const AT_ONCE = 4
  let round = $state(0)
  let following = $state(0)
  function stop() {
    round++
    following = 0
  }
  async function follow() {
    stop()
    const mine = round
    const queue = [...places]
    answers = new Map()
    following = queue.length
    const one = async () => {
      for (let address = queue.shift(); address && mine === round; address = queue.shift()) {
        const answer = await Panes.Follow(address).catch(() => ({ status: 0, problem: 'slow' }))
        if (mine === round) answers = new Map([...answers, [address, answer]])
      }
    }
    await Promise.all(Array.from({ length: AT_ONCE }, one))
    if (mine === round) following = 0
  }
  $effect(() => {
    void at
    untrack(() => {
      stop()
      answers = new Map()
    })
    return stop
  })

  // Pressed again, it goes on to the next of them.
  let last = $state<{ key: string; pane: number; turn: number }>()
  function go({ key, places }: Fault, id?: number) {
    const place = places.find((one) => one.pane === (id ?? last?.pane ?? pane?.id)) ?? places.find((one) => one.pane === pane?.id) ?? places[0]
    const turn = last?.key === key && last.pane === place.pane ? (last.turn + 1) % place.layers.length : 0
    last = { key, pane: place.pane, turn }
    show(place.pane, place.layers[turn])
  }
  // What was found, for someone who isn't here.
  const where = $derived(panes.map(({ id, width }) => ({ pane: id, width, address: address(id) })))
  const some = $derived(all !== undefined && !all.every(({ problem }) => problem === 'missing'))
  const NONE = 'There is no page to say anything about. Open one first.'
  let copied = $state('')
  async function copy(text: string) {
    await Clipboard.SetText(text)
    copied = text
  }
  /** Copies all of it, once there has been a look. */
  export async function copyAll() {
    await first
    if (!some) throw new Error(NONE)
    await copy(allAsMarkdown(found, unknown, where))
    say('Copied what Check found.')
  }
  /** Saves all of it where the user says, once there has been a look. */
  export async function save() {
    await first
    if (!some) throw new Error(NONE)
    const at = where.find(({ pane: id }) => id === pane?.id) ?? where[0]
    if (await Panes.SaveReport(at.address, allAsMarkdown(found, unknown, where))) say('Saved the report.')
  }
  const times = ({ places }: Fault) => Math.max(...places.map(({ layers }) => layers.length))
</script>

{#snippet does()}
  <button disabled={looking || panes.length === 0} onclick={() => look(undefined)}>Look again</button>
  {#if part === 'Found'}
    <button title="As Markdown" disabled={!some} onclick={() => attempt(copyAll())}>{some && copied === allAsMarkdown(found, unknown, where) ? 'Copied' : 'Copy all'}</button>
    <button title="A Markdown file with all of this" disabled={!some} onclick={() => attempt(save())}>Save a report</button>
  {/if}
{/snippet}

<Bench title={part} about={ABOUT[part]} {tabs} controls={part === 'View' ? undefined : does} {close}>
  {#if part === 'View'}
    <View {...seen} />
  {:else if !all}
    <p class="empty">Looking at the pages.</p>
  {:else if all.every(({ problem }) => problem === 'missing')}
    <p class="empty">No page is open.</p>
  {:else if part === 'Found'}
    <section aria-label="What needs a look">
      {#if found.length === 0}<p>Nothing was found. That doesn't mean that nothing is wrong.</p>{/if}
      <ul>
        {#each found as fault (fault.key)}
          <li>
            <div>
              <p class:bad={fault.bad}>{fault.about}{#if fault.colour}<i style:background={fault.colour}></i>{/if}</p>
              <p class="where">
                <code>{fault.name}</code>{#if fault.text}<q title={fault.text}>{fault.text}</q>{/if}{#if times(fault) > 1}<span>{times(fault)} times</span>{/if}
              </p>
            </div>
            <div class="in">
              {#if fault.places.length === panes.length && panes.length > 1}
                <span>Every pane</span>
              {:else}
                {#each fault.places as place (place.pane)}
                  {@const one = panes.find(({ id }) => id === place.pane)}
                  {#if one}<button class="width" aria-label="Show it in {nameOf(one)}" title={nameOf(one)} onclick={() => go(fault, one.id)}>{one.width}</button>{/if}
                {/each}
              {/if}
              <button aria-label="Show {fault.name}: {fault.about}" onclick={() => go(fault)}>{last?.key === fault.key && times(fault) > 1 ? 'Next' : 'Show'}</button>
              <button aria-label="Copy {fault.name}: {fault.about}" title="As Markdown" onclick={() => attempt(copy(oneAsMarkdown(fault, where)))}>{copied === oneAsMarkdown(fault, where) ? 'Copied' : 'Copy'}</button>
            </div>
          </li>
        {/each}
      </ul>
      {#each unknown as line (line)}<p class="unknown">{line}</p>{/each}
    </section>
  {:else}
    <section>
      {#if pane}<p class="of">In {nameOf(pane)}</p>{/if}
      {#if headings.length === 0}<p>The page has no headings.</p>{/if}
      <ol>
        {#each headings as { layer, level, text, skips } (layer)}
          <li style:padding-inline-start="{(level - 1) * 14}px">
            <button onclick={() => pane && show(pane.id, layer)}><b class:skips>h{level}</b> <span>{text}</span>{#if skips}<em>{level === 2 ? 'before any h1' : 'skips a level'}</em>{/if}</button>
          </li>
        {/each}
      </ol>
      <h3 class="links">Links</h3>
      <div class="follow">
        {#if places.length === 0}
          <p>No link leads away from this page.</p>
        {:else if following}
          <p role="status">Followed {answered.length} of {following}</p>
          <button onclick={stop}>Stop</button>
        {:else}
          <p>{#if answered.length === 0}They lead to {places.length === 1 ? '1 place' : `${places.length} places`}.{:else}{working} of {answered.length} work.{/if}</p>
          <button title="Asks each site once, without signing in as you" onclick={() => void follow()}>{answered.length ? 'Follow again' : 'Follow them'}</button>
        {/if}
      </div>
      {#if unsure.length > 0}
        <p class="unknown">These didn't say. Try them yourself.</p>
        <ul class="unsure">
          {#each unsure as { address, answer } (address)}<li><code title={address}>{brief(address)}</code><span>{answer.status || 'too slow'}</span></li>{/each}
        </ul>
      {/if}
    </section>
  {/if}
</Bench>

<style>
  i {
    display: inline-block;
    width: 14px;
    height: 14px;
    margin-inline-start: 6px;
    border: var(--stroke) solid var(--edge);
    vertical-align: -2px;
  }

  .empty {
    flex: 1;
    padding: 12px 20px;
  }

  section {
    flex: 1;
    min-height: 0;
    padding: 12px 20px 20px;
    overflow: auto;
    user-select: text;
  }

  h3 {
    margin: 0 0 4px;
    font: 500 var(--large)/24px var(--reading);
  }

  code {
    font: 400 12px/20px var(--code);
  }

  .of {
    margin-block-end: 6px;
    color: var(--quiet);
  }

  code {
    overflow-wrap: anywhere;
  }

  p {
    margin: 0;
  }

  ul,
  ol {
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .links {
    margin-block-start: 16px;
  }

  .follow {
    display: flex;
    gap: 12px;
    justify-content: space-between;
    align-items: center;
  }

  .unsure li {
    align-items: baseline;
    padding-block: 4px;
  }

  .unsure span {
    color: var(--quiet);
    font: 400 12px/20px var(--code);
    white-space: nowrap;
  }

  ul li {
    display: flex;
    gap: 20px;
    justify-content: space-between;
    align-items: center;
    padding-block: 8px;
    border-block-end: 1px solid var(--line);
  }

  .bad {
    font-weight: 500;
  }

  .where {
    display: flex;
    gap: 12px;
    align-items: baseline;
    color: var(--quiet);
    font-size: var(--small);
    line-height: 20px;
  }

  q {
    max-width: 40ch;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .in {
    display: flex;
    flex: none;
    gap: 6px;
    align-items: center;
  }

  .in span {
    color: var(--quiet);
    font-size: var(--small);
  }

  .width {
    min-height: 24px;
    padding: 0 6px;
    font: 400 12px/20px var(--code);
  }

  .unknown {
    margin-block-start: 8px;
    color: var(--quiet);
  }

  ol button {
    display: flex;
    gap: 8px;
    align-items: baseline;
    width: 100%;
    min-height: 28px;
    padding: 0 6px;
    border-color: transparent;
    background: none;
    font-weight: 400;
    text-align: start;
  }

  ol button:hover {
    background: var(--deep);
  }

  ol span {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  b {
    color: var(--quiet);
    font: 400 12px/20px var(--code);
  }

  .skips,
  em {
    color: var(--wrong);
  }

  em {
    flex: none;
    font-style: normal;
    font-weight: 500;
  }

  @container bench (max-width: 760px) {
    ul:not(.unsure) li {
      display: block;
    }

    .in {
      flex-wrap: wrap;
      margin-block-start: 8px;
    }

    .in > :nth-last-child(2) {
      margin-inline-start: auto;
    }

    .where {
      flex-wrap: wrap;
      gap: 0 12px;
    }

    q {
      max-width: 100%;
    }
  }
</style>
