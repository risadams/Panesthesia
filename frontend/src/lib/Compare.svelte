<!-- The page beside what it is meant to look like, with a design, a grid and guides over it, and beside how
     it was. -->
<script lang="ts">
  import type { Pane } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
  import Bench from './Bench.svelte'
  import { nameOf } from './devices'
  import Earlier from './Earlier.svelte'
  import Icon from './Icon.svelte'
  import { isNothing, nothing, number, readPicture, usualGrid, type Grid, type Laid } from './overlay'

  interface Props {
    panes: Pane[]
    /** The pane that was used last. */
    pane?: Pane
    pick: (pane: number) => void
    /** Whether it's compared with how it was, and not with a design. */
    earlier: boolean
    turn: (earlier: boolean) => void
    /** What lies over each. */
    laid: Record<number, Laid>
    lay: (pane: number, laid: Laid | undefined) => void
    attempt: (work: Promise<unknown>) => void
    close: () => void
  }

  const { panes, pane: usual, pick, earlier, turn, laid, lay, attempt, close }: Props = $props()

  /** The pane that is being laid over, or none for every one. */
  let only = $state<number>()
  const those = $derived(panes.some(({ id }) => id === only) ? panes.filter(({ id }) => id === only) : panes)
  const first = $derived(those[0])
  // What several have is shown as the first one has it.
  const now = $derived((first && laid[first.id]) ?? nothing())
  const picture = $derived(now.picture)
  const grid = $derived(now.grid)

  function change(part: (pane: Pane, was: Laid) => Partial<Laid>) {
    for (const pane of those) {
      const was = laid[pane.id] ?? nothing()
      const next = { ...was, ...part(pane, was) }
      lay(pane.id, isNothing(next) ? undefined : next)
    }
  }

  async function choose(input: HTMLInputElement) {
    const file = input.files?.[0]
    input.value = '' // So that the same file can be chosen again once it has changed.
    if (!file) return
    const picture = await readPicture(file)
    change((pane, was) => ({ picture, x: was.x, y: was.y, width: pane.width }))
  }

  const FIELDS = [
    { key: 'x', name: 'From the left', least: -10000 },
    { key: 'y', name: 'From the top', least: -100000 },
    { key: 'width', name: 'Width', least: 1 },
  ] as const
  const GRID = [
    { key: 'columns', name: 'Columns', least: 1, most: 48 },
    { key: 'gutter', name: 'Between them', least: 0, most: 500 },
    { key: 'margin', name: 'At the sides', least: 0, most: 2000 },
    { key: 'most', name: 'Widest, or 0', least: 0, most: 10000 },
  ] as const

  const sizing = (key: keyof Grid, value: number | undefined) => value !== undefined && change((_, { grid }) => (grid ? { grid: { ...grid, [key]: value } } : {}))
</script>

<Bench title="Compare" about={earlier ? 'What else moved when you changed something' : 'Lay a design, a grid or guides over the panes. The pages never know of it'} {close}>
  {#snippet controls()}
    <div class="group" role="group" aria-label="Compare the page">
      <button aria-pressed={!earlier} onclick={() => turn(false)}>With a design</button>
      <button aria-pressed={earlier} onclick={() => turn(true)}>With how it was</button>
    </div>
    {#if !earlier}
      <label class="for">
        <span>Over</span>
        <select bind:value={() => first && those.length === 1 && only ? String(only) : '', (id) => (only = Number(id) || undefined)}>
          <option value="">Every pane</option>
          {#each panes as pane (pane.id)}<option value={String(pane.id)}>{nameOf(pane)}, {pane.width}</option>{/each}
        </select>
      </label>
      <button disabled={those.every(({ id }) => isNothing(laid[id]))} onclick={() => those.forEach(({ id }) => lay(id, undefined))}>Clear</button>
    {/if}
  {/snippet}
  {#if earlier}
    <Earlier {panes} pane={usual} {pick} {attempt} />
  {:else}
    <div class="all">
      <section aria-labelledby="design">
        <h3 id="design">Design</h3>
        <label class="file" class:main={!picture}>
          <input type="file" accept="image/png,image/jpeg,image/webp,image/gif" onchange={({ currentTarget }) => attempt(choose(currentTarget))} />
          {picture ? 'Choose another picture' : 'Choose a picture'}
        </label>
        {#if picture}
          <p class="line"><strong>{picture.name}</strong> <span class="number">{picture.width} × {picture.height}</span> <button class="icon small" aria-label="Remove the picture" title="Remove" onclick={() => change(() => ({ picture: undefined }))}><Icon name="close" size={14} /></button></p>
          <div class="fields">
            {#each FIELDS as { key, name, least } (key)}
              <label>
                <span>{name}</span>
                <input
                  type="number"
                  min={least}
                  value={Math.round(now[key])}
                  oninput={({ currentTarget }) => {
                    const value = number(currentTarget.value, least, 100000)
                    if (value !== undefined) change(() => ({ [key]: value }))
                  }}
                />
              </label>
            {/each}
          </div>
          <label class="line"><span>Strength</span> <input type="range" min="0" max="100" step="5" value={now.strength} oninput={({ currentTarget }) => change(() => ({ strength: Number(currentTarget.value) }))} /> <output class="number">{now.strength}%</output></label>
          <label class="line"><input type="checkbox" checked={now.difference} onchange={({ currentTarget }) => change(() => ({ difference: currentTarget.checked, strength: currentTarget.checked ? 100 : 50 }))} /> Show only what differs. What is the same is black</label>
        {:else}
          <p>It's as wide as the pane to begin with, and scrolls along with the page.</p>
        {/if}
      </section>
      <section aria-labelledby="grid">
        <h3 id="grid">Grid</h3>
        <label class="line"><input type="checkbox" checked={grid !== undefined} onchange={({ currentTarget }) => change((pane) => ({ grid: currentTarget.checked ? usualGrid(pane.width) : undefined }))} /> Show columns</label>
        {#if grid}
          <div class="fields">
            {#each GRID as { key, name, least, most } (key)}
              <label><span>{name}</span> <input type="number" min={least} max={most} value={grid[key]} oninput={({ currentTarget }) => sizing(key, number(currentTarget.value, least, most))} /></label>
            {/each}
          </div>
        {/if}
      </section>
      <section aria-labelledby="guides">
        <h3 id="guides">Guides</h3>
        <div class="does">
          <button onclick={() => change((pane, { guides }) => ({ guides: [...guides, { down: true, at: Math.round(pane.width / 2) }] }))}>Down the page</button>
          <button onclick={() => change((_, { guides }) => ({ guides: [...guides, { down: false, at: 100 }] }))}>Across the page</button>
        </div>
        <ul>
          {#each now.guides as { down, at }, i (i)}
            {@const name = `${down ? 'From the left' : 'From the top'}`}
            <li>
              <label>
                <span>{name}</span>
                <input
                  type="number"
                  min="0"
                  value={at}
                  oninput={({ currentTarget }) => {
                    const value = number(currentTarget.value, 0, 100000)
                    if (value !== undefined) change((_, { guides }) => ({ guides: guides.map((one, at) => (at === i ? { ...one, down, at: value } : one)) }))
                  }}
                />
              </label>
              <button class="icon small" aria-label="Remove the guide at {at} {name.toLowerCase()}" title="Remove" onclick={() => change((_, { guides }) => ({ guides: guides.filter((_, at) => at !== i) }))}><Icon name="close" size={14} /></button>
            </li>
          {/each}
        </ul>
      </section>
    </div>
  {/if}
</Bench>

<style>
  .all {
    display: grid;
    flex: 1;
    grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
    gap: 20px 32px;
    align-content: start;
    padding: 16px 20px;
    overflow: auto;
    background: var(--paper);
  }

  h3 {
    margin-block-end: 8px;
  }

  p {
    margin-block: 8px;
    color: var(--quiet);
  }

  strong {
    min-width: 0;
    overflow-wrap: anywhere;
    color: var(--ink);
    font-weight: 500;
  }

  .for,
  .line,
  .does,
  li {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .line {
    margin-block: 8px;
  }

  .line input[type='checkbox'] {
    flex: none;
  }

  .fields {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(110px, 1fr));
    gap: 8px;
  }

  .fields span {
    display: block;
    color: var(--quiet);
    font-size: var(--small);
  }

  .fields input {
    width: 100%;
  }

  input[type='range'] {
    flex: 1;
    min-width: 60px;
    padding: 0;
    border: 0;
  }

  /* The label is the button, because a file field can't be given the window's look. */
  .file {
    display: inline-grid;
    box-sizing: border-box;
    place-items: center;
    height: 34px;
    padding: 0 12px;
    border: var(--stroke) solid var(--edge);
    border-radius: var(--corner);
    font-weight: 500;
  }

  .file.main {
    border-color: var(--accent);
    background: var(--accent);
    color: var(--on-accent);
  }

  .file input {
    position: absolute;
    width: 1px;
    height: 1px;
    padding: 0;
    opacity: 0;
  }

  .file:focus-within {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
  }

  ul {
    margin: 8px 0 0;
    padding: 0;
    list-style: none;
  }

  li {
    margin-block-end: 6px;
  }

  li label {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  li label span {
    width: 100px;
  }

  li input {
    width: 100px;
  }
</style>
