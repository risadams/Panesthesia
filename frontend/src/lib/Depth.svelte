<!-- A pane's page pulled apart in its sheets, to see what lies over what. -->
<script lang="ts">
  import { Events } from '@wailsio/runtime'
  import { untrack } from 'svelte'
  import { Service as Panes, type Pane, type Sheet, type Stacked } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
  import Bench, { type Tabs } from './Bench.svelte'
  import { nameOf } from './devices'
  import { newestOnly } from './input'
  import { heights, meets, reasonOf } from './stacking'

  interface Props {
    pane?: Pane
    /** Changes whenever its page does. */
    at: string
    tabs: Tabs
    /** Picks an element, and has every pane scroll to it. */
    show: (pane: number, layer: number) => void
    close: () => void
  }

  const { pane, at, tabs, show, close }: Props = $props()

  const REST = 1000
  const PROBLEMS: Record<string, string> = { missing: 'No page is open.', crashed: 'The page crashed.', asking: 'The page waits for an answer.' }

  let found = $state.raw<Stacked>()
  let picture = $state.raw<ImageBitmap>()
  const look = newestOnly(async (id: number) => {
    const [got, seen] = await Promise.all([Panes.Stack(id).catch(() => undefined), pictureOf(id)])
    if (id !== pane?.id) return
    found = got ?? found
    picture = seen
    await new Promise((done) => setTimeout(done, REST))
  })
  /** The pane as it is shown now. */
  async function pictureOf(id: number) {
    const canvas = document.querySelector<HTMLCanvasElement>(`#pane-${id} canvas`)
    return canvas && canvas.width > 1 ? createImageBitmap(canvas) : undefined
  }
  const size = $derived(pane ? `${pane.id} ${pane.width} ${pane.height}` : '')
  $effect(() => {
    void [at, size]
    untrack(() => pane && look(pane.id))
  })
  $effect(() => Events.On('grown', ({ data }) => pane?.id === data && look(pane.id)))

  const sheets = $derived(found?.plates ?? [])
  const lies = $derived(heights(sheets))
  const highest = $derived(Math.max(0, ...lies))

  let room = $state({ width: 0, height: 0 })
  // It is turned, so it needs more room than the pane does.
  const scale = $derived(pane && room.width > 0 ? Math.min((room.width * 0.62) / pane.width, (room.height * 0.8) / pane.height) : 0)
  let gap = $state(40)
  let turned = $state({ x: -12, y: -38 })
  const LIMIT = 80
  const clamp = (angle: number) => Math.min(LIMIT, Math.max(-LIMIT, angle))
  function turn(x: number, y: number) {
    turned = { x: clamp(turned.x + x), y: clamp(turned.y + y) }
  }
  let from: { x: number; y: number } | undefined
  function press(event: PointerEvent) {
    if (event.button !== 0) return
    ;(event.currentTarget as HTMLElement).setPointerCapture(event.pointerId)
    from = { x: event.clientX, y: event.clientY }
  }
  function drag(event: PointerEvent) {
    if (!from) return
    turn((from.y - event.clientY) / 3, (event.clientX - from.x) / 3)
    from = { x: event.clientX, y: event.clientY }
  }
  function keys(event: KeyboardEvent) {
    const step = { ArrowLeft: [0, -5], ArrowRight: [0, 5], ArrowUp: [5, 0], ArrowDown: [-5, 0] }[event.key]
    if (!step) return
    event.preventDefault()
    turn(step[0], step[1])
  }

  let pointed = $state<number>()

  /** Draws what is to be seen of one sheet. What lies over it hides the rest, which is left empty. */
  function draw({ box, parts }: Sheet, i: number) {
    return (canvas: HTMLCanvasElement) => {
      if (!picture || !pane) return
      const fine = picture.width / pane.width
      canvas.width = Math.max(1, Math.round(box.width * fine))
      canvas.height = Math.max(1, Math.round(box.height * fine))
      const pen = canvas.getContext('2d')
      if (!pen) return
      pen.scale(fine, fine)
      pen.translate(-box.x, -box.y)
      pen.save()
      pen.beginPath()
      for (const { x, y, width, height } of parts ?? []) pen.rect(x, y, width, height)
      pen.clip()
      pen.drawImage(picture, 0, 0, pane.width, pane.height)
      pen.restore()
      for (const above of sheets.slice(i + 1)) for (const part of above.parts ?? []) if (meets(part, box)) pen.clearRect(part.x, part.y, part.width, part.height)
    }
  }
</script>

<Bench title="Depth" about="The page pulled apart, to see what lies over what" {tabs} {close}>
  {#snippet controls()}
    <label>How far apart <input type="range" min="0" max="120" step="10" bind:value={gap} /></label>
    <button disabled={!pane} onclick={() => pane && look(pane.id)}>Look again</button>
  {/snippet}
  {#if !pane || found?.problem}
    <p class="empty">{PROBLEMS[found?.problem ?? 'missing'] ?? "The page didn't answer in time."}</p>
  {:else if !found}
    <p class="empty">Looking at the page.</p>
  {:else}
    <div class="sides">
      <section aria-label="Its sheets">
        <h3>{sheets.length === 1 ? '1 sheet' : `${sheets.length} sheets`} <small title={nameOf(pane)}>{pane.width}</small></h3>
        <p class="quiet">Each is drawn as one (CSS calls it a stacking context). The highest is first. Press one to show it in the panes.</p>
        <ol>
          {#each sheets.toReversed() as one (one.layer)}
            <li>
              <button onclick={() => show(pane.id, one.layer)} onpointerenter={() => (pointed = one.layer)} onpointerleave={() => (pointed = undefined)} onfocus={() => (pointed = one.layer)} onblur={() => (pointed = undefined)}>
                <code>{one.name}</code> <span>{reasonOf(one)}</span>
              </button>
            </li>
          {/each}
        </ol>
        {#if found.left > 0}<p class="quiet">{found.left} more lie under these.</p>{/if}
      </section>
      <!-- It takes the keys to be turned, as a slider does. -->
      <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
      <div
        class="space"
        role="group"
        aria-label="The page, pulled apart. The arrows turn it"
        tabindex="0"
        bind:clientWidth={room.width}
        bind:clientHeight={room.height}
        onpointerdown={press}
        onpointermove={drag}
        onlostpointercapture={() => (from = undefined)}
        onkeydown={keys}
      >
        <div class="page" style:width="{pane.width * scale}px" style:height="{pane.height * scale}px" style:transform="rotateX({turned.x}deg) rotateY({turned.y}deg) translateZ({(-highest * gap) / 2}px)">
          {#each sheets as one, i (one.layer)}
            <div
              class="sheet"
              class:pointed={pointed === one.layer}
              class:beside={pointed !== undefined && pointed !== one.layer}
              style:left="{one.box.x * scale}px"
              style:top="{one.box.y * scale}px"
              style:width="{one.box.width * scale}px"
              style:height="{one.box.height * scale}px"
              style:transform="translateZ({lies[i] * gap}px)"
            >
              <canvas {@attach draw(one, i)}></canvas>
              {#if pointed === one.layer}<b>{one.name}</b>{/if}
            </div>
          {/each}
        </div>
      </div>
    </div>
  {/if}
</Bench>

<style>
  label {
    display: flex;
    gap: 8px;
    align-items: center;
    font-weight: 500;
  }

  input {
    width: 100px;
    accent-color: var(--ink);
  }

  .empty {
    flex: 1;
    margin: 0;
    padding: 12px 20px;
    background: var(--paper);
  }

  .sides {
    display: grid;
    flex: 1;
    grid-template-columns: minmax(220px, 340px) minmax(0, 1fr);
    min-height: 0;
    background: var(--paper);
  }

  section {
    padding: 12px 20px;
    overflow: auto;
    border-inline-end: 1px solid var(--line);
  }

  h3 {
    margin: 0;
  }

  small,
  code {
    font: 400 12px/20px var(--code);
  }

  .quiet,
  small,
  span {
    margin: 0;
    color: var(--quiet);
  }

  .quiet,
  span {
    font-size: var(--small);
    line-height: 20px;
  }

  ol {
    margin: 8px 0 0;
    padding: 0;
    list-style: none;
  }

  ol button {
    display: block;
    width: 100%;
    padding: 4px 6px;
    border-color: transparent;
    background: none;
    font-weight: 400;
    text-align: start;
    white-space: normal;
  }

  ol button:hover {
    background: var(--deep);
  }

  code {
    display: block;
    overflow-wrap: anywhere;
  }

  .space {
    display: grid;
    place-items: center;
    min-height: 200px;
    overflow: hidden;
    cursor: grab;
    perspective: 1400px;
    touch-action: none;
  }

  .space:active {
    cursor: grabbing;
  }

  .space:focus-visible {
    outline-offset: -3px;
  }

  .page {
    position: relative;
    transform-style: preserve-3d;
  }

  .sheet {
    position: absolute;
    outline: 1px solid var(--still);
    background: color-mix(in srgb, var(--still) 8%, transparent);
  }

  .beside {
    opacity: 0.25;
  }

  .pointed {
    outline: 3px solid var(--accent);
  }

  canvas {
    display: block;
    width: 100%;
    height: 100%;
  }

  b {
    position: absolute;
    inset-block-end: 100%;
    inset-inline-start: 0;
    padding: 0 6px;
    background: var(--accent);
    color: var(--on-accent);
    font: 400 12px/20px var(--code);
    white-space: nowrap;
  }

  @container bench (max-width: 760px) {
    .sides {
      grid-template-columns: minmax(0, 1fr);
      grid-template-rows: minmax(200px, 1fr) minmax(0, 1fr);
    }

    section {
      order: 1;
      border-block-start: 1px solid var(--line);
      border-inline-end: 0;
    }
  }
</style>
