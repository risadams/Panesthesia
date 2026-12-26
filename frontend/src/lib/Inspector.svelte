<script lang="ts">
  import { Clipboard } from '@wailsio/runtime'
  import { Service as Panes, type Changed, type Element, type Pane } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
  import { untrack } from 'svelte'
  import Colours from './Colours.svelte'
  import { nameOf } from './devices'
  import Heard from './Heard.svelte'
  import Icon from './Icon.svelte'
  import OwnRule from './OwnRule.svelte'
  import Notes from './Notes.svelte'
  import { countOf, cssOf, differences, POSES, telling } from './inspect'
  import Over from './Over.svelte'
  import Rules from './Rules.svelte'

  interface Props {
    /** Those that are awake. */
    panes: Pane[]
    /** The pane whose box is shown, if the element is there. */
    used?: number
    /** What is picked, if anything is. */
    element?: Element
    /** Counts up each time something is picked. */
    picks: number
    /** What it is held as, such as hovered, whatever the pointer does. */
    held: string[]
    hold: (as: string) => void
    /** The rules that were changed. */
    changes: Changed[]
    /** How often a file of the site was saved. */
    saves: number
    /** Does something, and says so if it fails. */
    attempt: (work: Promise<unknown>) => void
    /** Whether the page's elements are shown as a tree. */
    layered: boolean
    layer: (on: boolean) => void
    /** Whether the next press in a pane picks. */
    aiming: boolean
    aim: (on: boolean) => void
    /** Which colour the next press takes, if it takes one. */
    taking: number | undefined
    take: (which: number | undefined) => void
    pick: (id: number) => void
    /** Picks an element of a pane by its number. */
    show: (id: number, layer: number) => void
    /** Shows the pane's page pulled apart. */
    apart: () => void
    /** The address of the page that is open. */
    at: string
    /** Picks what a note is about. */
    showNoted: (note: number) => Promise<unknown>
    visit: (address: string) => void
    close: () => void
  }

  const { panes, used, element, picks, held, hold, changes, saves, attempt, layered, layer, aiming, aim, taking, take, pick, show, apart, at, showNoted, visit, close }: Props = $props()

  const PROBLEMS: Record<string, string> = {
    missing: 'Not in this pane',
    hidden: 'Hidden',
    frame: 'In a frame from another site',
    busy: 'The page is too busy to say',
    crashed: 'The page has crashed',
    asking: 'The page waits for an answer',
  }

  const shapes = $derived((element?.shapes ?? []).filter(({ pane }) => panes.some(({ id }) => id === pane)))
  const there = $derived(shapes.filter(({ problem }) => !problem))
  const shape = $derived(there.find(({ pane }) => pane === used) ?? there[0])
  const differ = $derived(differences(shapes))
  const paneOf = (id: number) => panes.find((pane) => pane.id === id)
  const round = (value: number) => String(Math.round(value * 10) / 10)

  /** Four sides as CSS writes them. */
  function sides([top, right, bottom, left]: number[]) {
    const all = [top, right, bottom, left].map(round)
    if (all[1] === all[3]) all.pop()
    if (all.length === 3 && all[0] === all[2]) all.pop()
    if (all.length === 2 && all[0] === all[1]) all.pop()
    return all.join(' ')
  }
  // How it looks says when its rules may be others. Where it is doesn't.
  const stamp = $derived(`${element?.name} ${element?.path?.join()} ${shape?.styles?.map(({ value }) => value).join()}`)

  const css = $derived(cssOf(changes))
  let copied = $state('')
  async function copy() {
    await Clipboard.SetText(css)
    copied = css
  }
  // They are put back on other panes too, and the rules here are read again.
  let undone = $state(0)
  async function revert(id: number) {
    await Panes.Revert(id)
    undone++
  }
  // The words of what is picked, unless it has none of its own. What it says is changed once the field is
  // left, in every pane.
  let words = $state<string>()
  let draft = $state('')
  let ruled = $state(0)
  const speaks = $derived(shape && `${shape.pane} ${picks} ${changes.map(({ id, to }) => `${id} ${to}`).join()}`)
  $effect(() => {
    void speaks
    const pane = untrack(() => shape?.pane)
    if (!pane) return void (words = undefined)
    void Panes.Words(pane).then(
      (text) => {
        if (pane !== shape?.pane) return
        words = text
        draft = text.replace(/\s+/g, ' ')
      },
      () => (words = undefined),
    )
  })
  function reword() {
    if (!shape || words === undefined || draft === words.replace(/\s+/g, ' ')) return
    words = draft
    attempt(Panes.Reword(shape.pane, draft))
  }
  const inner = (whole: number, scale: number, from: number, to: number) => round(whole / scale - from - to)
</script>

<aside aria-label="Inspector">
  <header>
    <h2>Inspector</h2>
    <button aria-pressed={aiming && taking === undefined} onclick={() => aim(!aiming || taking !== undefined)}><Icon name="pick" size={16} />Pick an element</button>
    {#if !layered}<button onclick={() => layer(true)}>Layers</button>{/if}
    <button class="icon" aria-label="Close the inspector" title="Close" onclick={close}><Icon name="close" /></button>
  </header>
  {#if changes.length > 0}
    <section aria-label="Changes">
      <h3>{countOf(changes)}</h3>
      <p>In the panes only, until you undo it. No file is changed.</p>
      {#each changes as { id, kind, file, line, selector, missing, to, around } (id)}
        <div class="change">
          <code title={kind === 'words' ? `The words of ${selector}` : kind === 'own' ? [...(around ?? []), 'A rule of yours'].join(', ') : `${file}${line ? `:${line}` : ''}`}>{kind === 'words' ? `“${to}”` : selector}</code>
          {#if missing?.length}<span class="wrong">{missing.length === panes.length ? "This page doesn't have it" : `Not in ${missing.map((pane) => paneOf(pane)?.width).join(', ')}`}</span>{/if}
          <button aria-label="Undo the change to {selector}" onclick={() => attempt(revert(id))}>Undo</button>
        </div>
      {/each}
      <div class="all">
        <button onclick={() => attempt(copy())}>{copied === css ? 'Copied' : 'Copy the CSS'}</button>
        {#if changes.length > 1}<button onclick={() => attempt(revert(0))}>Undo all</button>{/if}
      </div>
    </section>
  {/if}
  {#if !element?.name}
    <p>{aiming && taking === undefined ? 'Press anything in a pane, and it is found in the others too.' : 'Nothing is picked.'}</p>
    {#if element && shapes[0]?.problem}<p class="wrong">{PROBLEMS[shapes[0].problem]}, so it can't be picked.</p>{/if}
  {:else}
    <section>
      <h3 class="name">{element.name}</h3>
      <p class="path">{element.path?.join(' › ')}</p>
      <div class="poses" role="group" aria-label="Hold it as">
        <span>Hold it as</span>
        {#each Object.entries(POSES) as [as, name] (as)}<button aria-pressed={held.includes(as)} onclick={() => hold(as)}>{name}</button>{/each}
      </div>
      {#if words !== undefined}
        <label class="words">
          Its words
          <input
            type="text"
            bind:value={draft}
            autocomplete="off"
            onkeydown={(event) => {
              if (event.isComposing) return
              if (event.key === 'Enter') reword()
              if (event.key === 'Escape') draft = words ?? ''
            }}
            onblur={reword}
          />
        </label>
      {/if}
    </section>

    {#if shape}
      <section>
        <h3>Box <span class="number">{paneOf(shape.pane)?.width}</span></h3>
        <div class="box margin">
          <span>margin</span><span>{sides(shape.margin)}</span>
          <div class="box border">
            <span>border</span><span>{sides(shape.border)}</span>
            <div class="box padding">
              <span>padding</span><span>{sides(shape.padding)}</span>
              <div class="box content">
                {inner(shape.box.width, shape.scale, shape.border[1] + shape.padding[1], shape.border[3] + shape.padding[3])} ×
                {inner(shape.box.height, shape.scale, shape.border[0] + shape.padding[0], shape.border[2] + shape.padding[2])}
              </div>
            </div>
          </div>
        </div>
      </section>
    {/if}

    {#if shape}
      {@const { pane, box } = shape}
      <Over {pane} stamp="{stamp} {box.x} {box.y} {box.width} {box.height}" show={(layer) => show(pane, layer)} {apart} />
      <Heard {pane} stamp="{stamp} {undone} {saves}" />
    {/if}

    {#if shape}
      <section aria-label="Its CSS">
        <h3>Its CSS <span class="number">{paneOf(shape.pane)?.width}</span></h3>
        <Rules pane={shape.pane} stamp="{stamp} {held.join()} {undone} {saves} {ruled}" {attempt} />
      </section>
    {/if}

    <section>
      <h3>In every pane</h3>
      <table>
        <tbody>
          {#each shapes as { pane, problem, box, scale } (pane)}
            {@const own = paneOf(pane)}
            {#if own}
              <tr class:on={pane === shape?.pane}>
                <th scope="row"><button aria-label="Pick {nameOf(own)}" title={nameOf(own)} onclick={() => pick(pane)}>{own.width}</button></th>
                <td class:wrong={problem}>{problem ? (PROBLEMS[problem] ?? problem) : `${round(box.width / scale)} × ${round(box.height / scale)}`}</td>
              </tr>
            {/if}
          {/each}
        </tbody>
      </table>
    </section>

    <section>
      <h3>What differs</h3>
      {#each differ as { name, values } (name)}
        <dl>
          <dt>{name}</dt>
          {#each values as { value, panes: having } (value)}
            <dd><code>{value || 'none'}</code> <span class="number">{having.map((id) => paneOf(id)?.width).join(', ')}</span></dd>
          {/each}
        </dl>
      {:else}
        <p>{there.length > 1 ? 'Only its size, if anything.' : 'It shows in one pane only.'}</p>
      {/each}
    </section>

    {#if shape}
      <section>
        <details>
          <summary>All its styles <span class="number">{paneOf(shape.pane)?.width}</span></summary>
          {#each telling(shape) as { name, value } (name)}
            <dl class="line"><dt>{name}</dt><dd><code>{value}</code></dd></dl>
          {/each}
        </details>
      </section>
    {/if}
  {/if}
  {#if panes.length > 0}<OwnRule pane={shape?.pane ?? (panes.find(({ id }) => id === used) ?? panes[0]).id} name={element?.name ?? ''} {attempt} added={() => ruled++} />{/if}
  <Notes pane={shape?.pane} name={element?.name ?? ''} {at} show={showNoted} {visit} {attempt} />
  <Colours {taking} {take} {attempt} />
</aside>

<style>
  aside {
    flex: none;
    box-sizing: border-box;
    width: 340px;
    overflow: auto;
    border-inline-start: 1px solid var(--line);
    background: var(--warm);
    user-select: text;
  }

  header {
    position: sticky;
    z-index: 1;
    inset-block-start: 0;
    display: flex;
    align-items: center;
    gap: 8px;
    height: 48px;
    padding-inline: 16px 8px;
    border-block-end: 1px solid var(--line);
    background: var(--warm);
  }

  h2 {
    flex: 1;
    font-size: 18px;
    line-height: 24px;
  }

  header button:not(.icon) {
    display: flex;
    align-items: center;
    gap: 6px;
    padding-inline: 10px;
  }

  header [aria-pressed='true'] {
    background: var(--ink);
    color: var(--paper);
  }

  aside > p {
    padding: 12px 16px 0;
  }

  section {
    padding: 12px 16px;
    border-block-end: 1px solid var(--line);
  }

  h3 {
    margin-block-end: 6px;
  }

  .name {
    margin: 0;
    font: 500 15px/22px var(--code);
    overflow-wrap: anywhere;
  }

  .change,
  .all {
    display: flex;
    gap: 8px;
    align-items: center;
    margin-block-start: 6px;
  }

  .change code {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    font-size: 12px;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .change .wrong {
    font-size: var(--small);
  }

  .path {
    color: var(--quiet);
    font: 400 12px/20px var(--code);
  }

  .poses {
    display: flex;
    flex-wrap: wrap;
    gap: 4px;
    align-items: center;
    margin-block-start: 8px;
    font-size: var(--small);
  }

  .poses button {
    min-height: 26px;
    padding: 0 8px;
  }

  .poses [aria-pressed='true'] {
    background: var(--ink);
    color: var(--paper);
  }

  .words {
    display: grid;
    gap: 4px;
    margin-block-start: 8px;
    font-size: var(--small);
  }

  .words input {
    width: 100%;
    height: 30px;
    padding: 0 8px;
  }

  .wrong {
    color: var(--wrong);
  }

  .box {
    display: grid;
    grid-template-columns: 1fr auto;
    gap: 2px 8px;
    padding: 4px 8px 8px;
    border: var(--stroke) solid var(--edge);
    background: var(--paper);
    font: 400 12px/20px var(--code);
  }

  .box > .box {
    grid-column: 1 / -1;
  }

  .margin {
    border-style: dashed;
  }

  .content {
    display: block;
    padding-block: 6px;
    text-align: center;
  }

  table {
    width: 100%;
    border-spacing: 0;
    font: 400 12px/20px var(--code);
  }

  th {
    width: 64px;
    padding: 0;
    text-align: start;
  }

  th button {
    width: 56px;
    min-height: 24px;
    padding: 0 6px;
    border-color: transparent;
    background: none;
    font: inherit;
    text-align: start;
  }

  .on th button {
    border-color: var(--accent);
  }

  dl {
    margin: 0 0 8px;
  }

  dt {
    font: 500 12px/20px var(--code);
  }

  dd {
    display: flex;
    gap: 8px;
    justify-content: space-between;
    margin: 0;
    padding-inline-start: 12px;
  }

  dd code {
    font-size: 12px;
    overflow-wrap: anywhere;
  }

  dd .number {
    flex: none;
    max-width: 50%;
    text-align: end;
  }

  .line {
    display: grid;
    grid-template-columns: 130px 1fr;
    margin: 0;
  }

  summary {
    font-size: var(--large);
    font-weight: 500;
  }

  details dl:first-of-type {
    margin-block-start: 6px;
  }
</style>
