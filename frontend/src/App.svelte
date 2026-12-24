<script lang="ts">
  import { Events } from '@wailsio/runtime'
  import { SvelteSet } from 'svelte/reactivity'
  import { Service as About } from '../bindings/github.com/risadams/panesthesia/internal/about'
  import { Service as Panes, type Ask, type Pane, type Place, type Question, type Tip } from '../bindings/github.com/risadams/panesthesia/internal/panes'
  import { Service as AgentService, type State } from '../bindings/github.com/risadams/panesthesia/internal/agent'
  import { followPictures, type Picture } from './lib/frames'
  import Agent from './lib/Agent.svelte'
  import Icon from './lib/Icon.svelte'
  import PaneView from './lib/PaneView.svelte'
  import Questions from './lib/Questions.svelte'
  import { onMac, shortcut } from './lib/shortcuts'

  const version = About.Version()

  let panes = $state(load())
  let address = $state('')
  let zoom = $state(0.5)
  let problem = $state('')

  // Where the panes are, and which of them was used last. The address is that one's.
  let places = $state<Record<number, Place>>({})
  let used = $state<number>()
  const place = $derived<Place | undefined>(places[used ?? 0] ?? Object.values(places)[0])
  let field = $state<HTMLInputElement>()
  // Nothing takes away what is being typed. Once it is asked for, it stays until the pane goes there.
  let entry = $state<'none' | 'typing' | 'asked'>('none')
  function went(data: Place) {
    if (data.turn < (places[data.pane]?.turn ?? 0)) return // It crossed with something newer.
    // The first that is heard of may be a pane that has already got there.
    if (entry === 'asked' && data.pane === (place?.pane ?? data.pane) && data.address !== (place?.address ?? '')) entry = 'none'
    places[data.pane] = data
  }
  $effect(() => Events.On('went', ({ data }) => went(data)))
  /** Finds out where the panes are, in case they said so before anyone was listening. */
  async function locate() {
    for (const place of (await Panes.Places()) ?? []) went(place)
  }
  $effect(() => {
    if (place?.address && entry === 'none') address = place.address
  })

  /** Where a pane is, if that isn't where the address says. */
  function elsewhere(id: number) {
    const page = (address: string) => address.split('#')[0]
    const own = places[id]?.address
    if (!own || !place?.address || page(own) === page(place.address)) return ''
    return own.replace(/^https?:\/\//, '')
  }

  let stopped = $state(false)
  $effect(() => Events.On('stopped', () => void (stopped = true)))

  async function restart(all: Promise<Pane[]>) {
    stopped = false
    const was = place?.address
    places = {}
    question = ask = undefined
    panes = all
    try {
      await all
      if (was) await Panes.Open(was)
    } catch (error) {
      problem = reason(error)
    }
  }

  async function go(where: string) {
    problem = ''
    try {
      await Panes.Go(where)
    } catch (error) {
      problem = reason(error)
    }
  }

  /** The panes, to be changed in place. */
  async function load() {
    const all = $state((await Panes.Panes()) ?? [])
    void locate()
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

  let agent = $state.raw<State>()
  let agentShows = $state(false)
  $effect(() => {
    const stop = Events.On('agent', ({ data }) => void (agent = data))
    void AgentService.State().then((state) => (agent ??= state))
    return stop
  })

  function attempt(work: Promise<unknown>) {
    problem = ''
    work.catch((error: unknown) => (problem = reason(error)))
  }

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
    return `${message.charAt(0).toUpperCase()}${message.slice(1)}${/ (Is|Are|Does|Do) [^.]*$/.test(message) ? '?' : '.'}`
  }

  // Every key goes to the page being typed in, Tab included, but for a few that a browser keeps for
  // itself. F6 is the way out, as it is between the parts of a browser's own window.
  const mac = onMac()
  function keys(event: KeyboardEvent) {
    const does = shortcut(event, mac)
    if (!does || does === 'system') return
    event.preventDefault()
    if (does === 'address') return field?.select()
    if (does !== 'parts') return event.repeat ? undefined : void go(does)
    const stops = [...document.querySelectorAll<HTMLElement>('[data-stop]')]
    const at = stops.indexOf(document.activeElement as HTMLElement)
    stops.at((at + (event.shiftKey ? -1 : 1)) % stops.length)?.focus()
  }

  async function open(event: SubmitEvent) {
    event.preventDefault()
    problem = ''
    const wanted = address
    entry = 'asked'
    try {
      const full = await Panes.Open(wanted)
      if (address === wanted) address = full
      await locate()
    } catch (error) {
      problem = reason(error)
    }
  }

  // The side buttons that some mice have.
  function side(event: MouseEvent) {
    const where = { 3: 'back', 4: 'forward' }[event.button]
    if (!where) return
    event.preventDefault()
    if (event.type === 'mouseup') void go(where)
  }
</script>

<svelte:window onkeydown={keys} onmousedown={side} onmouseup={side} />

<header>
  <h1>Panesthesia</h1>
  <form onsubmit={open}>
    <div>
      <button type="button" class="icon" aria-label="Back" title="Back" disabled={!place?.back} onclick={() => go('back')}><Icon name="back" /></button>
      <button type="button" class="icon" aria-label="Forward" title="Forward" disabled={!place?.forward} onclick={() => go('forward')}><Icon name="forward" /></button>
      {#if place?.loading}
        <button type="button" class="icon" aria-label="Stop" title="Stop loading" onclick={() => go('stop')}><Icon name="stop" /></button>
      {:else}
        <button type="button" class="icon" aria-label="Reload" title="Reload" disabled={!place?.address} onclick={() => go('reload')}><Icon name="reload" /></button>
      {/if}
    </div>
    <input
      data-stop
      aria-label="Address"
      bind:this={field}
      bind:value={address}
      oninput={() => (entry = 'typing')}
      onblur={() => (entry = entry === 'typing' ? 'none' : entry)}
      placeholder="localhost:5173"
      autocomplete="off"
      spellcheck="false"
      required
    />
    <button class="main">Open</button>
  </form>
  <label>
    Zoom
    <select bind:value={zoom}>
      {#each [0.25, 0.5, 0.75, 1] as size (size)}
        <option value={size}>{size * 100}%</option>
      {/each}
    </select>
  </label>
  <label><input type="checkbox" bind:checked={together} /> Sync panes</label>
  {#if agent}
    <button aria-expanded={agentShows} onclick={() => (agentShows = !agentShows)}>Agent{agent.on ? `: ${agent.agent || 'waiting'}` : ''}</button>
    {#if agent.on && !agentShows}<button onclick={() => attempt(AgentService.Stop())}>Stop the agent</button>{/if}
  {/if}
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

{#if agent?.wants}
  {@const { id, site, address } = agent.wants}
  <section class="notice" role="alert">
    <p>{agent.agent} wants to open {site} in the panes. It could then read what you see there.</p>
    <code>{address}</code>
    <button onclick={() => attempt(AgentService.Allow(id, true))}>Allow</button>
    <button onclick={() => attempt(AgentService.Allow(id, false))}>Don't allow</button>
  </section>
{/if}

{#if stopped}
  <section class="notice" role="alert">
    <p>The browser that draws the panes has stopped.</p>
    <button onclick={() => restart(load())}>Start it again</button>
  </section>
{/if}

{#if problem}
  <p class="notice" role="alert">{problem}</p>
{/if}

<div class="work">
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
          elsewhere={elsewhere(pane.id)}
          crashed={places[pane.id]?.crashed ?? false}
          use={() => (used = pane.id)}
          picked={used === pane.id}
          answered={() => (ask = undefined)}
          tip={tip?.pane === pane.id ? tip.text : ''}
          change={(wanted) => change(all, wanted)}
          bind:synced={() => !alone.has(pane.id), (synced) => void (synced ? alone.delete(pane.id) : alone.add(pane.id))}
        />
      {/each}
    </main>
  {:catch error}
    <section>
      <p role="alert">{reason(error)}</p>
      <button onclick={() => restart(load())}>Try again</button>
    </section>
  {/await}
  {#if agent && agentShows}
    <Agent {agent} {attempt} close={() => (agentShows = false)} />
  {/if}
</div>

<style>
  header {
    display: flex;
    flex: none;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px 16px;
    padding: 8px 20px;
    border-bottom: 1px solid var(--edge);
    background: var(--warm);
  }

  form {
    display: flex;
    flex: 1 1 26rem;
    align-items: center;
    gap: 8px;
  }

  form div {
    display: flex;
    flex: none;
  }

  form input {
    flex: 1;
    min-width: 0;
    font: 400 14px/20px var(--code);
  }

  .icon {
    display: grid;
    place-items: center;
    width: 40px;
    padding: 0;
    border-color: transparent;
    background: none;
  }

  label {
    display: flex;
    align-items: center;
    gap: 8px;
    white-space: nowrap;
  }

  .notice {
    display: flex;
    flex: none;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px 16px;
    padding: 10px 20px;
    border-bottom: 1px solid var(--edge);
  }

  section:not(.notice) {
    padding: 20px;
  }

  p.notice {
    color: var(--wrong);
  }

  .work {
    display: flex;
    flex: 1;
    min-height: 0;
  }

  .work > p {
    padding: 20px;
  }

  main {
    display: flex;
    flex: 1;
    gap: 24px;
    align-items: start;
    min-width: 0;
    padding: 20px;
    overflow: auto;
  }
</style>
