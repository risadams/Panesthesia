<script lang="ts">
  import { Service as Panes, type Changed, type Element, type Pane } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
  import { untrack } from 'svelte'
  import { nameOf } from './devices'
  import Fold from './Fold.svelte'
  import Heard from './Heard.svelte'
  import OwnRule from './OwnRule.svelte'
  import { differences, POSES, telling } from './inspect'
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
    /** Whether the next press in a pane picks. */
    aiming: boolean
    pick: (id: number) => void
    /** Picks an element of a pane by its number. */
    show: (id: number, layer: number) => void
    /** Shows the pane's page pulled apart. */
    apart: () => void
  }

  const { panes, used, element, picks, held, hold, changes, saves, attempt, aiming, pick, show, apart }: Props = $props()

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
  const styles = $derived(shape ? telling(shape) : [])
  /** What the panes make of it, in a few words. */
  const alike = $derived.by(() => {
    const without = shapes.length - there.length
    const sizes = new Set(there.map(({ box, scale }) => `${round(box.width / scale)} ${round(box.height / scale)}`))
    const parts = [
      without > 0 && `not in ${without}`,
      differ.length > 0 ? `${differ.length} ${differ.length === 1 ? 'style differs' : 'styles differ'}` : there.length > 1 && (sizes.size > 1 ? 'only its size differs' : 'the same'),
    ]
    return parts.filter(Boolean).join(', ')
  })
  const inner = (whole: number, scale: number, from: number, to: number) => round(whole / scale - from - to)
</script>

<div class="all">
  {#if !element?.name}
    <p class="none">{aiming ? 'Press anything in a pane, and it is found in the others too.' : 'Nothing is picked.'}</p>
    {#if element && shapes[0]?.problem}<p class="none wrong">{PROBLEMS[shapes[0].problem]}, so it can't be picked.</p>{/if}
  {:else}
    <section>
      <h3 class="name">{element.name}</h3>
      <p class="path">{element.path?.join(' › ')}</p>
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
      <Fold name="Its CSS" says={`in ${nameOf(paneOf(shape.pane) ?? panes[0])}`} open>
        <Rules pane={shape.pane} stamp="{stamp} {held.join()} {saves} {ruled}" {attempt} />
      </Fold>
    {/if}

    <Fold name="In every pane" says={alike} open>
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
      {#if differ.length > 0}
        <h3 class="differs">What differs</h3>
        {#each differ as { name, values } (name)}
          <dl>
            <dt>{name}</dt>
            {#each values as { value, panes: having } (value)}
              <dd><code>{value || 'none'}</code> <span class="number">{having.map((id) => paneOf(id)?.width).join(', ')}</span></dd>
            {/each}
          </dl>
        {/each}
      {/if}
    </Fold>

    <Fold name="Hold it as" says={held.length > 0 ? held.map((as) => POSES[as]?.toLowerCase() ?? as).join(', ') : 'as it is'}>
      <div class="poses" role="group" aria-label="Hold it as">
        {#each Object.entries(POSES) as [as, name] (as)}<button aria-pressed={held.includes(as)} onclick={() => hold(as)}>{name}</button>{/each}
      </div>
    </Fold>

    {#if shape}
      {@const { pane, box } = shape}
      {@const size = `${inner(box.width, shape.scale, shape.border[1] + shape.padding[1], shape.border[3] + shape.padding[3])} × ${inner(box.height, shape.scale, shape.border[0] + shape.padding[0], shape.border[2] + shape.padding[2])}`}
      <Fold name="Box" says="{size}, padding {sides(shape.padding)}">
        <div class="box margin">
          <span>margin</span><span>{sides(shape.margin)}</span>
          <div class="box border">
            <span>border</span><span>{sides(shape.border)}</span>
            <div class="box padding">
              <span>padding</span><span>{sides(shape.padding)}</span>
              <div class="box content">{size}</div>
            </div>
          </div>
        </div>
      </Fold>
      <Heard {pane} stamp="{stamp} {saves}" />
      <Over {pane} stamp="{stamp} {box.x} {box.y} {box.width} {box.height}" show={(layer) => show(pane, layer)} {apart} />
      <Fold name="All its styles" says={String(styles.length)}>
        {#each styles as { name, value } (name)}
          <dl class="line"><dt>{name}</dt><dd><code>{value}</code></dd></dl>
        {/each}
      </Fold>
    {/if}
  {/if}
  {#if panes.length > 0}
    <OwnRule
      pane={shape?.pane ?? (panes.find(({ id }) => id === used) ?? panes[0]).id}
      name={element?.name ?? ''}
      count={changes.filter(({ kind }) => kind === 'own').length}
      {attempt}
      added={() => ruled++}
    />
  {/if}
</div>

<style>
  .all {
    flex: 1;
    min-height: 0;
    overflow: auto;
    user-select: text;
  }

  .none {
    padding: 12px 20px;
  }

  section {
    padding: 12px 20px;
    border-block-end: 1px solid var(--line);
  }

  .differs {
    margin-block: 10px 6px;
  }

  .name {
    margin: 0;
    font: 500 15px/22px var(--code);
    overflow-wrap: anywhere;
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
</style>
