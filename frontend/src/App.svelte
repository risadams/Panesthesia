<script lang="ts">
  import { Events } from '@wailsio/runtime'
  import { SvelteSet } from 'svelte/reactivity'
  import { Service as About } from '../bindings/github.com/risadams/panesthesia/internal/about'
  import { Service as Panes, type Ask, type Pane, type Question, type Tip } from '../bindings/github.com/risadams/panesthesia/internal/panes'
  import { followPictures, type Picture } from './lib/frames'
  import PaneView from './lib/PaneView.svelte'
  import Questions from './lib/Questions.svelte'

  const version = About.Version()

  let panes = $state(load())
  let address = $state('')
  let zoom = $state(0.5)
  let problem = $state('')
  let opening = $state(false)

  /** The panes, to be changed in place. */
  async function load() {
    const all = $state((await Panes.Panes()) ?? [])
    return all
  }

  /** Has a pane be what it is asked to be. If it can't, it stays as it was. */
  async function change(all: Pane[], wanted: Pane) {
    problem = ''
    try {
      await Panes.Change(wanted)
      all[all.findIndex(({ id }) => id === wanted.id)] = wanted
    } catch (error) {
      problem = reason(error)
    }
  }

  // What is done in one pane is done in all of them, but for those that are on their own.
  let together = $state(true)
  const alone = new SvelteSet<number>()
  let notes = $state<Record<number, string>>({})

  $effect(() => Events.On('followed', ({ data }) => void (notes[data.pane] = data.problem)))

  // What the pane that is used would open outside its page. Only one does at a time.
  let ask = $state.raw<Ask>()
  let tip = $state.raw<Tip>()
  $effect(() => Events.On('asked', ({ data }) => void (ask = data)))
  $effect(() => Events.On('tipped', ({ data }) => void (tip = data)))

  let question = $state.raw<Question>()
  $effect(() => Events.On('questioned', ({ data }) => void (question = data.kind ? data : undefined)))

  function sync(all: Pane[]) {
    return () => {
      if (all.length > 0) void Panes.Together(all.map(({ id }) => id).filter((id) => together && !alone.has(id)))
    }
  }

  const shows: Record<number, ((picture: Picture) => void) | undefined> = {}

  function pictures(pane: number, show: (picture: Picture) => void) {
    shows[pane] = show
    return () => {
      shows[pane] = undefined
    }
  }

  // It starts once the panes are there to draw on, because a picture is only handed over once.
  function follow() {
    const stop = new AbortController()
    void followPictures((picture) => shows[picture.pane]?.(picture), stop.signal)
    return () => stop.abort()
  }

  // Go's errors are written to be read. They start in lower case, as Go's do.
  function reason(error: unknown) {
    const message = error instanceof Error ? error.message : String(error)
    return `${message.charAt(0).toUpperCase()}${message.slice(1)}.`
  }

  // Every key goes to the page being typed in, Tab included. F6 is the way out, as it is between the
  // parts of a browser's own window.
  function move(event: KeyboardEvent) {
    if (event.key !== 'F6') return
    event.preventDefault()
    const stops = [...document.querySelectorAll<HTMLElement>('[data-stop]')]
    const at = stops.indexOf(document.activeElement as HTMLElement)
    stops.at((at + (event.shiftKey ? -1 : 1)) % stops.length)?.focus()
  }

  async function open(event: SubmitEvent) {
    event.preventDefault()
    problem = ''
    opening = true
    try {
      address = await Panes.Open(address)
    } catch (error) {
      problem = reason(error)
    } finally {
      opening = false
    }
  }
</script>

<svelte:window onkeydown={move} />

<header>
  <h1>Panesthesia</h1>
  <form onsubmit={open}>
    <label>Address <input data-stop bind:value={address} placeholder="localhost:5173" autocomplete="off" spellcheck="false" required /></label>
    <button disabled={opening}>Open</button>
    <label>
      Zoom
      <select bind:value={zoom}>
        {#each [0.25, 0.5, 0.75, 1] as size (size)}
          <option value={size}>{size * 100}%</option>
        {/each}
      </select>
    </label>
    <label><input type="checkbox" bind:checked={together} /> Sync panes</label>
  </form>
  {#await version then value}
    <small>Version {value}</small>
  {:catch}
    <p role="alert">The backend didn't answer.</p>
  {/await}
</header>

{#if question}
  {@const { id } = question}
  {#key id}
    <Questions {question} answer={(answer) => void Panes.Answer(id, answer)} />
  {/key}
{/if}

{#if problem}
  <p role="alert">{problem}</p>
{/if}

{#await panes}
  <p>Starting the browser…</p>
{:then all}
  <main {@attach follow} {@attach sync(all)}>
    {#each all as pane (pane.id)}
      <PaneView
        {pane}
        {zoom}
        {pictures}
        {together}
        note={notes[pane.id]}
        ask={ask?.pane === pane.id && ask.kind ? ask : undefined}
        answered={() => (ask = undefined)}
        tip={tip?.pane === pane.id ? tip.text : ''}
        change={(wanted) => change(all, wanted)}
        bind:synced={() => !alone.has(pane.id), (synced) => void (synced ? alone.delete(pane.id) : alone.add(pane.id))}
      />
    {/each}
  </main>
{:catch error}
  <p role="alert">{reason(error)}</p>
  <button onclick={() => (panes = load())}>Try again</button>
{/await}
