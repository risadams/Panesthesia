<!-- A picture of a pane, to draw on before it is shown to somebody. -->
<script lang="ts">
  import { Service as Panes, type Shot } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
  import Icon from './Icon.svelte'
  import { asBase64, asPNG, centred, copyPicture, drawMarked, meant, nudged, takeShot, type Kind, type Mark } from './marking'
  import { reason } from './reason'

  interface Props {
    shot: Shot
    /** The pane that it is of. */
    pane: number
    /** Says what came of it. */
    say: (what: string) => void
    close: () => void
  }

  const { shot, pane, say, close }: Props = $props()

  const KINDS: { kind: Kind; name: string; about: string }[] = [
    { kind: 'arrow', name: 'Arrow', about: 'Drag to where it points' },
    { kind: 'box', name: 'Box', about: 'Drag around something' },
    { kind: 'words', name: 'Words', about: 'Press where they go' },
    { kind: 'blur', name: 'Blur', about: "Drag over what others shouldn't read" },
  ]

  let kind = $state<Kind>('arrow')
  let marks = $state<Mark[]>([])
  let drawing = $state<Mark>()
  let picture = $state.raw<ImageBitmap>()
  let problem = $state('')
  let canvas = $state<HTMLCanvasElement>()
  let words = $state<HTMLInputElement>()
  const last = $derived(marks.at(-1))

  function attempt(work: Promise<unknown>) {
    problem = ''
    work.catch((error: unknown) => (problem = reason(error)))
  }

  $effect(() => {
    let over = false
    attempt(
      takeShot(shot.number)
        .then((blob) => createImageBitmap(blob))
        .then((made) => (over ? made.close() : (picture = made))),
    )
    return () => {
      over = true
      picture?.close()
    }
  })

  $effect(() => {
    if (canvas && picture) drawMarked(canvas, picture, drawing ? [...marks, drawing] : marks, shot)
  })

  function add(mark: Mark) {
    marks.push(mark)
    if (mark.kind === 'words') requestAnimationFrame(() => words?.select())
  }

  function at(event: PointerEvent) {
    const box = (event.currentTarget as HTMLElement).getBoundingClientRect()
    return { x: ((event.clientX - box.left) / box.width) * shot.width, y: ((event.clientY - box.top) / box.height) * shot.height }
  }
  function press(event: PointerEvent) {
    if (event.button !== 0 || !picture) return
    ;(event.currentTarget as HTMLElement).setPointerCapture(event.pointerId)
    drawing = { kind, ...at(event), width: 0, height: 0, text: kind === 'words' ? 'Look here' : '' }
  }
  function move(event: PointerEvent) {
    if (!drawing) return
    const { x, y } = at(event)
    drawing = kind === 'words' ? { ...drawing, x, y } : { ...drawing, width: x - drawing.x, height: y - drawing.y }
  }
  function release() {
    if (drawing && meant(drawing)) add(drawing)
    drawing = undefined
  }

  function keys(event: KeyboardEvent) {
    const moved = last && nudged(last, event.key, event.shiftKey, shot)
    if (event.key === 'Enter') add(centred(kind, shot))
    else if (event.key === 'Delete' || event.key === 'Backspace') marks.pop()
    else if (moved) marks[marks.length - 1] = moved
    else return
    event.preventDefault()
  }

  const made = () => (canvas ? asPNG(canvas) : Promise.reject(new Error('there is no picture yet')))
  async function copy() {
    await copyPicture(made())
    say('Copied the picture.')
    close()
  }
  async function save() {
    if (!(await Panes.SaveShot(pane, await asBase64(await made())))) return
    say('Saved the picture.')
    close()
  }

  const open = (element: HTMLDialogElement) => element.showModal()
</script>

<dialog aria-labelledby="marker" onclose={close} {@attach open}>
  <div class="all">
    <header>
      <h2 id="marker">Mark the picture</h2>
      <div class="group" role="group" aria-label="Draw">
        {#each KINDS as { kind: one, name, about } (one)}
          <button aria-pressed={kind === one} title={about} onclick={() => (kind = one)}>{name}</button>
        {/each}
      </div>
      {#if last?.kind === 'words'}<input bind:this={words} aria-label="The words" maxlength="80" autocomplete="off" bind:value={last.text} />{/if}
      <button disabled={marks.length === 0} onclick={() => marks.pop()}>Undo</button>
      <div class="ends">
        <button class="main" disabled={!picture} onclick={() => attempt(copy())}>Copy</button>
        <button disabled={!picture} onclick={() => attempt(save())}>Save</button>
        <button class="icon" aria-label="Close" title="Close" onclick={close}><Icon name="close" /></button>
      </div>
    </header>
    {#if problem}<p class="wrong" role="alert">{problem}</p>{/if}
    <div class="table">
      <!-- What is drawn with a pointer can be placed with the keys as well. -->
      <!-- svelte-ignore a11y_no_interactive_element_to_noninteractive_role -->
      <canvas
        bind:this={canvas}
        tabindex="0"
        role="application"
        aria-label="The picture, with {marks.length === 1 ? '1 mark' : `${marks.length} marks`}"
        aria-describedby="how"
        width={shot.width}
        height={shot.height}
        onpointerdown={press}
        onpointermove={move}
        onpointerup={release}
        onpointercancel={() => (drawing = undefined)}
        onkeydown={keys}
      ></canvas>
    </div>
    <p id="how" class="note">{KINDS.find((one) => one.kind === kind)?.about}. With keys, Enter adds one in the middle, the arrows move it, and Shift with the arrows sizes it.</p>
  </div>
</dialog>

<style>
  dialog {
    box-sizing: border-box;
    width: calc(100% - 64px);
    max-width: none;
    height: calc(100% - 64px);
    max-height: none;
    padding: 0;
    border: var(--stroke) solid var(--edge);
    border-radius: var(--corner-large);
    background: var(--paper);
    color: var(--ink);
  }

  dialog::backdrop {
    background: rgb(20 16 14 / 45%);
  }

  .all {
    display: flex;
    flex-direction: column;
    height: 100%;
  }

  header {
    display: flex;
    flex: none;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px 12px;
    padding: 12px 20px;
    border-block-end: 1px solid var(--line);
  }

  input {
    flex: 0 1 240px;
    min-width: 120px;
  }

  .ends {
    display: flex;
    gap: 8px;
    align-items: center;
    margin-inline-start: auto;
  }

  .table {
    display: grid;
    flex: 1;
    grid-template: minmax(0, 1fr) / minmax(0, 1fr);
    place-items: center;
    min-height: 0;
    padding: 16px;
    background: var(--deep);
  }

  canvas {
    max-width: 100%;
    max-height: 100%;
    min-height: 0;
    cursor: crosshair;
    touch-action: none;
  }

  .note,
  .wrong {
    flex: none;
    padding: 8px 20px;
  }

  .note {
    color: var(--quiet);
  }

  .wrong {
    color: var(--wrong);
  }
</style>
