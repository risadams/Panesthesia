<!-- What someone chooses for the app itself. Each choice counts as it is made. -->
<script lang="ts">
  import { untrack } from 'svelte'
  import { Service as Panes, type Header, type Options, type Set as Saved } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
  import Icon from './Icon.svelte'
  import { reason } from './reason'
  import { theme, useTheme, type Theme } from './theme.svelte'

  interface Props {
    options: Options
    changed: (options: Options) => void
    sets: Saved[]
    /** The open page, whose site is the likeliest to want a header. */
    address: string
    close: () => void
  }

  const { options, changed, sets, address, close }: Props = $props()

  // What the panes were drawn by when this opened is what they are drawn by until the next launch.
  const before = untrack(() => options.browser)
  let browsers = $state<string[]>([])
  void Panes.Browsers().then((all) => (browsers = all ?? []))

  let name = $state('')
  let width = $state(1024)
  let height = $state(768)
  let touch = $state(false)
  let problem = $state('')
  const devices = $derived(options.devices ?? [])

  async function choose(part: Partial<Options>) {
    problem = ''
    try {
      changed(await Panes.Choose({ ...options, ...part }))
      return true
    } catch (error) {
      problem = reason(error)
      return false
    }
  }

  async function add(event: SubmitEvent) {
    event.preventDefault()
    if (await choose({ devices: [...devices, { name, width, height, touch }] })) name = ''
  }

  let headers = $state.raw<Header[]>([])
  void Panes.Headers().then((all) => (headers = all ?? []))
  const fresh = () => ({ site: untrack(() => (URL.canParse(address) ? new URL(address).host : '')), name: '', value: '', keep: false })
  let header = $state(fresh())
  let refused = $state('')

  async function sending(change: Promise<Header[] | null>) {
    refused = ''
    try {
      headers = (await change) ?? []
      return true
    } catch (error) {
      refused = reason(error)
      return false
    }
  }

  async function send(event: SubmitEvent) {
    event.preventDefault()
    const { value, ...rest } = header
    if (await sending(Panes.SendHeader(rest, value))) header = fresh()
  }

  // A list's value for a set begins with "set ", because a set can have any name.
  const start = $derived(options.start === 'set' ? `set ${options.set}` : options.start)
  function begin(value: string) {
    void choose(value.startsWith('set ') ? { start: 'set', set: value.slice(4) } : { start: value, set: '' })
  }

  const open = (element: HTMLDialogElement) => element.showModal()
</script>

<!-- A press beside it is on the dialog itself, because what is in it fills it. -->
<dialog aria-labelledby="options" onclose={close} onpointerdown={(event) => event.target === event.currentTarget && event.currentTarget.close()} {@attach open}>
  <div class="all">
    <header>
      <h2 id="options">Options</h2>
      <form method="dialog"><button class="icon" aria-label="Close" title="Close"><Icon name="close" /></button></form>
    </header>

    <label>
      <span>Start with</span>
      <select bind:value={() => start, begin}>
        <option value="left">Everything as it was left</option>
        <option value="panes">The panes, without a page</option>
        {#if sets.length > 0}
          <optgroup label="A saved set">
            {#each sets as set (set.name)}<option value="set {set.name}">{set.name}</option>{/each}
          </optgroup>
        {/if}
      </select>
    </label>

    <label>
      <span>Window</span>
      <select bind:value={() => theme(), (wanted: Theme) => useTheme(wanted)}>
        <option value="">As this computer</option>
        <option value="light">Light</option>
        <option value="dark">Dark</option>
      </select>
    </label>

    <label>
      <span>Draw the panes with</span>
      <select aria-describedby="browser" bind:value={() => options.browser, (browser: string) => void choose({ browser })}>
        <option value="">Chrome, or Edge without it</option>
        {#each ['Chrome', 'Edge'] as one (one)}
          <option value={one} disabled={!browsers.includes(one)}>{one}{browsers.length > 0 && !browsers.includes(one) ? ', not installed' : ''}</option>
        {/each}
      </select>
    </label>
    <p id="browser" class="note" role="status">
      {#if options.browser !== before}<strong>This counts from the next start.</strong>{/if}
      Each has a profile of its own, so you sign in to your sites again in the other.
    </p>
    <p class="note warns">
      The panes don't warn you of dangerous sites, as your everyday browser does. To do that, the browser would tell Google or Microsoft about the pages you open. Open only sites that you trust.
    </p>

    <section aria-labelledby="sizes">
      <h3 id="sizes">Your own sizes</h3>
      {#if devices.length === 0}
        <p class="note">None yet. Add a pane offers them beside its own.</p>
      {:else}
        <ul>
          {#each devices as device (device.name)}
            <li>
              <strong>{device.name}</strong>
              <span class="number">{device.width} × {device.height}{device.touch ? ', touch' : ''}</span>
              <button class="icon small" aria-label="Remove {device.name}" title="Remove" onclick={() => void choose({ devices: devices.filter((one) => one !== device) })}><Icon name="close" size={14} /></button>
            </li>
          {/each}
        </ul>
      {/if}
      <form class="add" onsubmit={add}>
        <input class="name" aria-label="Name" placeholder="Name" maxlength="60" autocomplete="off" required bind:value={name} />
        <input aria-label="Width" type="number" min="200" max="4000" required bind:value={width} />
        by
        <input aria-label="Height" type="number" min="200" max="4000" required bind:value={height} />
        <label class="check"><input type="checkbox" bind:checked={touch} /> Touch</label>
        <button>Add</button>
      </form>
    </section>
    {#if problem}<p class="wrong" role="alert">{problem}</p>{/if}

    <section aria-labelledby="headers">
      <h3 id="headers">Headers for a site</h3>
      <p class="note">Every pane sends them to that site, and to no other that its pages load from. A value isn't shown again, and an agent never gets it.</p>
      {#if headers.length > 0}
        <ul>
          {#each headers as one (`${one.site} ${one.name}`)}
            <li>
              <strong>{one.name}</strong>
              <span class="number">{one.site.replace('https://', '')}{one.keep ? ', kept' : ''}</span>
              <button class="icon small" aria-label="Stop sending {one.name}" title="Stop sending" onclick={() => void sending(Panes.StopHeader(one))}><Icon name="close" size={14} /></button>
            </li>
          {/each}
        </ul>
      {/if}
      <form class="add" onsubmit={send}>
        <input class="name" aria-label="Site" placeholder="staging.example.com" autocomplete="off" spellcheck="false" required bind:value={header.site} />
        <input class="name" aria-label="Header" placeholder="Header" maxlength="100" autocomplete="off" spellcheck="false" required bind:value={header.name} />
        <input class="name" aria-label="Value" placeholder="Value" type="password" maxlength="8000" autocomplete="off" required bind:value={header.value} />
        <label class="check"><input type="checkbox" aria-describedby="kept" bind:checked={header.keep} /> Keep after closing</label>
        <button>Send it</button>
      </form>
      <p id="kept" class="note">One that is kept is written as it is, readable, to <code>headers.json</code> in Panesthesia's folder on this computer.</p>
      {#if refused}<p class="wrong" role="alert">{refused}</p>{/if}
    </section>
  </div>
</dialog>

<style>
  dialog {
    box-sizing: border-box;
    width: min(600px, calc(100% - 48px));
    max-height: calc(100% - 96px);
    margin: 72px auto auto;
    padding: 0;
    overflow: auto;
    border: 1px solid var(--edge);
    border-radius: 6px;
    background: var(--paper);
    color: var(--ink);
  }

  dialog::backdrop {
    background: rgb(20 16 14 / 45%);
  }

  .all {
    display: grid;
    gap: 12px;
    padding: 16px 20px 20px;
  }

  header {
    display: flex;
    align-items: center;
    justify-content: space-between;
  }

  .all > label {
    display: grid;
    grid-template-columns: 180px 1fr;
    align-items: center;
    gap: 12px;
  }

  .note {
    margin: 0;
    color: var(--quiet);
  }

  #browser,
  .warns {
    margin-inline-start: 192px;
  }

  #browser strong {
    display: block;
    color: var(--ink);
  }

  section {
    padding-block-start: 12px;
    border-block-start: 1px dashed var(--line);
  }

  h3 {
    margin-block-end: 4px;
    color: var(--teal);
  }

  ul {
    margin: 0;
    padding: 0;
    list-style: none;
  }

  li {
    display: flex;
    align-items: center;
    gap: 12px;
  }

  li .number {
    margin-inline-start: auto;
  }

  strong {
    overflow-wrap: anywhere;
  }

  .add {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px;
    margin-block-start: 12px;
  }

  .add input[type='number'] {
    width: 84px;
    font-family: var(--code);
    font-size: 14px;
  }

  .name {
    flex: 1 1 140px;
    min-width: 0;
  }

  .check {
    display: flex;
    align-items: center;
    gap: 6px;
  }

  @media (width < 560px) {
    .all > label {
      grid-template-columns: 1fr;
      gap: 4px;
    }

    #browser,
    .warns {
      margin-inline-start: 0;
    }
  }
</style>
