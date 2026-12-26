<!-- The page beside how it was: what is kept of it, what differs, and both pictures over each other. -->
<script lang="ts">
  import { untrack } from 'svelte'
  import { Service as Panes, type Compared, type Earlier, type Pane } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
  import { nameOf } from './devices'
  import { has, holds, told, when } from './earlier'
  import Icon from './Icon.svelte'

  interface Props {
    panes: Pane[]
    /** The pane that was used last. */
    pane?: Pane
    pick: (pane: number) => void
    attempt: (work: Promise<unknown>) => void
  }

  const { panes, pane, pick, attempt }: Props = $props()

  let all = $state.raw<Earlier[]>([])
  let chosen = $state<string>()
  let busy = $state('')
  let compared = $state.raw<Compared>()
  let pictures = $state.raw<{ was: ImageBitmap; now: ImageBitmap }>()
  let split = $state(50)
  let marked = $state(true)
  let at = $state(-1)
  const one = $derived(all.find(({ id }) => id === chosen))
  const boxes = $derived(compared?.boxes ?? [])
  const width = $derived(Math.max(compared?.wasSize.width ?? 0, compared?.nowSize.width ?? 0))
  const height = $derived(Math.max(compared?.wasSize.height ?? 0, compared?.nowSize.height ?? 0))

  $effect(() => untrack(() => attempt(Panes.Earliers().then((kept) => (all = kept ?? [])))))

  function clear() {
    pictures?.was.close()
    pictures?.now.close()
    pictures = compared = undefined
    at = -1
  }
  $effect(() => clear)

  async function during<T>(what: string, work: () => Promise<T>) {
    if (busy) return
    busy = what
    try {
      return await work()
    } finally {
      busy = ''
    }
  }

  const keep = () =>
    during('Keeping', async () => {
      const made = await Panes.KeepEarlier()
      all = [made, ...all]
      chosen = made.id
      clear()
    })

  const read = async (which: string, number: number) => {
    const response = await fetch(`/frames?${which}=${number}`)
    if (!response.ok) throw new Error('the picture is gone')
    return createImageBitmap(await response.blob())
  }
  const compare = (id: string, pane: number) =>
    during('Comparing', async () => {
      chosen = id
      clear()
      const got = await Panes.Compare(id, pane)
      const [was, now] = await Promise.all([read('was', got.was), read('now', got.now)])
      pictures = { was, now }
      compared = got
    })

  async function remove(id: string) {
    await Panes.RemoveEarlier(id)
    all = id ? all.filter((one) => one.id !== id) : []
    if (id === chosen || !id) {
      clear()
      chosen = undefined
    }
  }

  const paint = (picture: ImageBitmap) => (canvas: HTMLCanvasElement) => void canvas.getContext('2d')?.drawImage(picture, 0, 0)

  let marks = $state<HTMLElement[]>([])
  function next() {
    at = (at + 1) % boxes.length
    marks[at]?.scrollIntoView({ block: 'center', inline: 'center' })
  }

  function slide(event: PointerEvent) {
    if (event.buttons !== 1) return
    const box = (event.currentTarget as HTMLElement).getBoundingClientRect()
    split = Math.round(Math.min(100, Math.max(0, ((event.clientX - box.left) / box.width) * 100)))
  }
</script>

<div class="sides">
  <section aria-label="What is kept">
    <button class="main" disabled={busy !== '' || panes.length === 0} onclick={() => attempt(keep())}>{busy === 'Keeping' ? 'Keeping it' : 'Keep how it is now'}</button>
    {#if all.length === 0}
      <p>Keep a picture of the page in every pane, change something, and compare. The pictures stay on this computer until you remove them.</p>
    {:else}
      <ul>
        {#each all as earlier (earlier.id)}
          <li class:chosen={earlier.id === chosen}>
            <button aria-pressed={earlier.id === chosen} onclick={() => ((chosen = earlier.id), clear())}>
              <strong>{when(earlier.at)}</strong>
              <span title={earlier.address}>{earlier.address}</span>
              <small>{holds(earlier)}</small>
            </button>
            <button class="icon small" aria-label="Remove what was kept {when(earlier.at).toLowerCase()}" title="Remove" onclick={() => attempt(remove(earlier.id))}><Icon name="close" size={14} /></button>
          </li>
        {/each}
      </ul>
      {#if all.length > 1}<button onclick={() => attempt(remove(''))}>Remove all of them</button>{/if}
    {/if}
  </section>
  <section class="view" aria-label="What differs">
    {#if one}
      <div class="bar">
        <div class="group" role="group" aria-label="Compare in">
          {#each panes as each (each.id)}
            <button aria-pressed={compared !== undefined && each.id === pane?.id} disabled={busy !== '' || !has(one, each)} title={has(one, each) ? undefined : 'No pane of this size was kept then'} onclick={() => (pick(each.id), attempt(compare(one.id, each.id)))}>{nameOf(each)}</button>
          {/each}
        </div>
        {#if compared}
          <span role="status">{told(compared)}</span>
          {#if boxes.length > 0}
            <button onclick={next}>Next</button>
            <label class="check"><input type="checkbox" bind:checked={marked} /> Mark them</label>
          {/if}
        {:else}
          <span role="status">{busy === 'Comparing' ? 'Comparing' : 'Press a pane to compare it.'}</span>
        {/if}
      </div>
      {#if compared && pictures}
        <label class="slider"><span>Before</span> <input type="range" min="0" max="100" aria-label="How much of the page shows as it was" bind:value={split} /> <span>Now</span></label>
        <!-- svelte-ignore a11y_no_noninteractive_tabindex -->
        <div class="scroll" tabindex="0" role="region" aria-label="Both pictures">
          <div class="both" style:width="{width}px" style:aspect-ratio="{width} / {height}" role="presentation" onpointerdown={slide} onpointermove={slide}>
            {#key pictures}
              <canvas class="now" width={pictures.now.width} height={pictures.now.height} style:width="{(pictures.now.width / width) * 100}%" {@attach paint(pictures.now)}></canvas>
              <div class="was" style:clip-path="inset(0 {100 - split}% 0 0)">
                <canvas width={pictures.was.width} height={pictures.was.height} style:width="{(pictures.was.width / width) * 100}%" {@attach paint(pictures.was)}></canvas>
              </div>
            {/key}
            <div class="line" style:left="{split}%"></div>
            {#if marked}
              {#each boxes as box, i (i)}
                <div bind:this={marks[i]} class="mark" class:at={i === at} style:left="{(box.x / width) * 100}%" style:top="{(box.y / height) * 100}%" style:width="{(box.width / width) * 100}%" style:height="{(box.height / height) * 100}%"></div>
              {/each}
            {/if}
          </div>
        </div>
      {/if}
    {/if}
  </section>
</div>

<style>
  .sides {
    display: grid;
    flex: 1;
    grid-template-columns: minmax(260px, 320px) minmax(0, 1fr);
    min-height: 0;
    background: var(--paper);
  }

  section {
    min-width: 0;
    padding: 12px 20px;
    overflow: auto;
  }

  .view {
    display: flex;
    flex-direction: column;
    gap: 8px;
    border-inline-start: 1px solid var(--line);
    overflow: hidden;
  }

  p {
    margin-block-start: 10px;
    color: var(--quiet);
  }

  ul {
    margin: 10px 0;
    padding: 0;
    list-style: none;
  }

  li {
    display: flex;
    align-items: center;
    gap: 4px;
    border-block-end: 1px solid var(--line);
  }

  li button:first-child {
    display: grid;
    flex: 1;
    min-width: 0;
    padding: 6px 8px;
    border: 0;
    border-radius: 0;
    background: none;
    text-align: start;
  }

  .chosen {
    background: var(--deep);
  }

  li span,
  li small {
    overflow: hidden;
    color: var(--quiet);
    font: 400 12px/18px var(--code);
    text-overflow: ellipsis;
  }

  .bar,
  .slider,
  .check {
    display: flex;
    flex: none;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px 12px;
  }

  .bar span {
    color: var(--quiet);
  }

  .bar .group {
    flex-wrap: wrap;
    max-width: 100%;
  }

  .slider {
    flex-wrap: nowrap;
  }

  .slider input {
    flex: 1;
    min-width: 60px;
    padding: 0;
    border: 0;
  }

  .scroll {
    flex: 1;
    min-height: 0;
    overflow: auto;
    border: var(--stroke) solid var(--edge);
    background: var(--deep);
  }

  .scroll:focus-visible {
    outline-offset: -2px;
  }

  .both {
    position: relative;
    max-width: 100%;
    margin-inline: auto;
    overflow: hidden;
    background: var(--deep);
    cursor: ew-resize;
    touch-action: pan-y;
  }

  canvas {
    display: block;
    background: #fff;
  }

  .was {
    position: absolute;
    inset: 0;
    background: var(--deep);
  }

  .line {
    position: absolute;
    inset-block: 0;
    width: 2px;
    margin-inline-start: -1px;
    background: var(--accent);
    pointer-events: none;
  }

  .mark {
    position: absolute;
    outline: 2px solid var(--wrong);
    pointer-events: none;
  }

  .mark.at {
    outline-width: 4px;
  }

  @container bench (max-width: 760px) {
    .sides {
      display: block;
      overflow: auto;
    }

    .view {
      border-block-start: 1px solid var(--line);
      border-inline-start: 0;
      overflow: visible;
    }

    .scroll {
      max-height: 420px;
    }
  }
</style>
