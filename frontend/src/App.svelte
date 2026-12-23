<script lang="ts">
  import { Service as About } from '../bindings/github.com/risadams/panesthesia/internal/about'
  import { Service as Panes } from '../bindings/github.com/risadams/panesthesia/internal/panes'
  import { followPictures, type Picture } from './lib/frames'
  import PaneView from './lib/PaneView.svelte'

  const version = About.Version()

  let panes = $state(Panes.Panes())
  let address = $state('')
  let zoom = $state(0.5)
  let problem = $state('')
  let opening = $state(false)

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
  </form>
  {#await version then value}
    <small>Version {value}</small>
  {:catch}
    <p role="alert">The backend didn't answer.</p>
  {/await}
</header>

{#if problem}
  <p role="alert">{problem}</p>
{/if}

{#await panes}
  <p>Starting the browser…</p>
{:then all}
  <main {@attach follow}>
    {#each all ?? [] as pane (pane.id)}
      <PaneView {pane} {zoom} {pictures} />
    {/each}
  </main>
{:catch error}
  <p role="alert">{reason(error)}</p>
  <button onclick={() => (panes = Panes.Panes())}>Try again</button>
{/await}
