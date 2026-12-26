<script lang="ts">
  import Bench from './Bench.svelte'
  import { nameOf } from './devices'
  import Fold from './Fold.svelte'
  import { foldOf, turned } from './named'
  import { AGENTS, NETWORK, told, WISHES } from './settings'
  import { LANGUAGES, PLACES, ZONES } from './where'
  import type { Pane } from '../../bindings/github.com/risadams/panesthesia/internal/panes'

  interface Props {
    pane: Pane
    /** Whether it does what the others do, and whether any do. */
    synced: boolean
    together: boolean
    /** The sessions that there are. */
    sessions: string[]
    change: (part: Partial<Pane>) => Promise<void>
    /** Gives it the canvas to itself. */
    focus: () => void
    remove: () => void
    close: () => void
  }

  let { pane, synced = $bindable(), together, sessions, change, focus, remove, close }: Props = $props()

  let form: HTMLElement
  const name = $derived(`${pane.width} by ${pane.height}`)

  // Go's limits (internal/panes/emulate.go).
  const LEAST = 200
  const MOST = 4000

  async function set(event: Event, key: Exclude<keyof Pane, 'id'>) {
    const field = event.currentTarget as HTMLInputElement
    if (!field.checkValidity()) return void field.reportValidity()
    const value = { checkbox: field.checked, number: field.valueAsNumber }[field.type] ?? (key === 'density' || key === 'slowed' ? Number(field.value) : field.value)
    await change({ [key]: value })
    // If it couldn't be changed, the field says what still is.
    if (field.type === 'checkbox') field.checked = Boolean(pane[key])
    else field.value = String(key === 'density' ? density : key === 'slowed' ? (pane.slowed ?? 0) : (pane[key] ?? ''))
  }

  // With a list to choose from, WebKit takes Enter as an answer to the list and not to the field, which
  // then counts only once it is left.
  function enter(event: KeyboardEvent) {
    const field = event.currentTarget as HTMLInputElement
    if (event.key === 'Enter') setTimeout(() => (field.blur(), field.focus()))
  }

  const fold = $derived(foldOf(pane))

  // Zero is what a pane had that was kept from before they had one.
  const density = $derived(pane.density || 1)
  const DENSITIES = [1, 1.5, 2, 3, 4]

  const THICKEST = 150
  const TAKEN = [
    { key: 'notch', name: 'Notch', about: 'At the top, or at both sides when the pane is wider than high' },
    { key: 'strip', name: 'Strip', about: 'At the bottom, for swiping' },
    { key: 'bars', name: 'Bars', about: "By how much the browser's bars make the page less high" },
  ] as const

  // What is being typed is of this pane, also when a press goes to another. Its field is left before
  // that one is shown here.
  function leave({ target }: Event) {
    const at = document.activeElement
    if (at instanceof HTMLElement && form.contains(at) && !form.contains(target as Node)) at.blur()
  }
</script>

<svelte:window onpointerdowncapture={leave} />

<Bench title="Pane" heading={nameOf({ ...pane, scheme: '', network: '', slowed: 0 })} number="{pane.width} × {pane.height}" about="What the page is told, and what it takes" {close}>
  <div class="all" bind:this={form}>
    <div class="groups">
      <div class="fields size">
        <label>
          Width
          <input type="number" min={LEAST} max={MOST} required value={pane.width} onchange={(event) => set(event, 'width')} />
        </label>
        <label>
          Height
          <input type="number" min={LEAST} max={MOST} required value={pane.height} onchange={(event) => set(event, 'height')} />
        </label>
        <div class="does">
          <button type="button" onclick={() => void change(turned(pane))}>Turn on its side</button>
          {#if fold}<button type="button" onclick={() => void change({ ...fold.pane, scheme: pane.scheme, motion: pane.motion })}>{fold.name.endsWith('open') ? 'Open it' : 'Fold it'}</button>{/if}
          <button type="button" onclick={focus}>Focus</button>
          <button type="button" onclick={remove}>Remove</button>
        </div>
        <label>
          Density
          <select value={String(density)} onchange={(event) => set(event, 'density')}>
            {#each DENSITIES.includes(density) ? DENSITIES : [...DENSITIES, density].sort((a, b) => a - b) as one (one)}
              <option value={String(one)}>{one}{one === 1 ? ', as on a desktop' : one === 3 ? ', as on most phones' : ''}</option>
            {/each}
          </select>
        </label>
        <label class="check">
          <input type="checkbox" checked={pane.touch} onchange={(event) => set(event, 'touch')} />
          Touch screen
        </label>
        <label class="check">
          <input type="checkbox" bind:checked={synced} disabled={!together} aria-label="Move the {name} pane with the others" />
          Moves with the others
        </label>
      </div>
      <Fold name="What the visitor asks for" says={told.asks(pane)} open>
        <div class="fields">
          <label>
            Colours
            <select value={pane.scheme} onchange={(event) => set(event, 'scheme')}>
              <option value="">As this computer</option>
              <option value="light">Light</option>
              <option value="dark">Dark</option>
            </select>
          </label>
          <label>
            Motion
            <select value={pane.motion} onchange={(event) => set(event, 'motion')}>
              <option value="">As this computer</option>
              <option value="reduce">Reduced</option>
              <option value="no-preference">Not reduced</option>
            </select>
          </label>
          <label>
            Contrast
            <select value={pane.contrast ?? ''} onchange={(event) => set(event, 'contrast')}>
              <option value="">As this computer</option>
              <option value="more">More</option>
              <option value="less">Less</option>
            </select>
          </label>
          {#each WISHES as { key, name } (key)}
            <label class="check">
              <input type="checkbox" checked={pane[key] ?? false} onchange={(event) => set(event, key)} />
              {name}
            </label>
          {/each}
        </div>
      </Fold>
      <Fold name="Where the visitor is" says={told.where(pane)}>
        <div class="fields">
          <label>
            Language
            <input list="languages-{pane.id}" placeholder="As this computer" pattern={'[A-Za-z]{2,3}(-[A-Za-z0-9]{2,8}){0,3}'} title="Such as ar or en-GB" value={pane.language ?? ''} onkeydown={enter} onchange={(event) => set(event, 'language')} />
          </label>
          <label class="check">
            <input type="checkbox" checked={pane.rtl ?? false} onchange={(event) => set(event, 'rtl')} />
            Laid out from right to left
          </label>
          <label>
            Time zone
            <input list="zones-{pane.id}" placeholder="As this computer" value={pane.zone ?? ''} onkeydown={enter} onchange={(event) => set(event, 'zone')} />
          </label>
          <label>
            Place
            <input list="places-{pane.id}" placeholder="Not told" title="Latitude and longitude, such as 30.04, 31.24" value={pane.place ?? ''} onkeydown={enter} onchange={(event) => set(event, 'place')} />
          </label>
        </div>
      </Fold>
      <Fold name="The browser" says={told.browser(pane)}>
        <div class="fields">
          <label>
            Says it is
            <select value={pane.agent} onchange={(event) => set(event, 'agent')}>
              {#each Object.entries(AGENTS) as [key, name] (key)}<option value={key}>{name}</option>{/each}
            </select>
          </label>
          <label>
            Network
            <select value={pane.network ?? ''} onchange={(event) => set(event, 'network')}>
              {#each Object.entries(NETWORK) as [key, name] (key)}<option value={key}>{name}</option>{/each}
            </select>
          </label>
          <label>
            Processor
            <select value={String(pane.slowed ?? 0)} onchange={(event) => set(event, 'slowed')}>
              <option value="0">This computer's</option>
              <option value="2">2 times slower</option>
              <option value="4">4 times slower</option>
              <option value="6">6 times slower</option>
            </select>
          </label>
          <p>Most changes to what a page learns as it loads, such as the density or the language, load it again. Every pane is drawn by Chromium, whatever it says it is.</p>
        </div>
      </Fold>
      <Fold name="What a phone takes" says={told.phone(pane)}>
        <div class="fields">
          {#each TAKEN as { key, name, about } (key)}
            <label title={about}>
              {name}
              <input type="number" min="0" max={key === 'bars' ? Math.floor(pane.height / 2) : THICKEST} required value={pane[key] ?? 0} onchange={(event) => set(event, key)} />
            </label>
          {/each}
          <label class="check">
            <input type="checkbox" checked={pane.keys ?? false} onchange={(event) => set(event, 'keys')} />
            A keyboard for its fields
          </label>
          <label class="check" title={pane.session ? 'A pane with a sign-in of its own has no apps' : "Without the browser's bars, and with a display mode of standalone"}>
            <input type="checkbox" disabled={!!pane.session} checked={pane.installed ?? false} onchange={(event) => set(event, 'installed')} />
            As an installed app
          </label>
        </div>
      </Fold>
      <Fold name="Its own site and sign-in" says={told.own(pane)}>
        <div class="fields">
          <label>
            Site
            <input placeholder="As the others" spellcheck="false" autocomplete="off" title="Such as staging.example.com" value={pane.own ?? ''} onchange={(event) => set(event, 'own')} />
          </label>
          <label class="check">
            <input type="checkbox" disabled={!pane.own} checked={!pane.stays} onchange={(event) => change({ stays: !event.currentTarget.checked })} />
            On the same page as the others
          </label>
          <label>
            Sign-in
            <input list="sessions-{pane.id}" disabled={pane.installed} placeholder="Shared" maxlength="60" spellcheck="false" autocomplete="off" title="Any name, such as Anna or Signed out" value={pane.session ?? ''} onkeydown={enter} onchange={(event) => set(event, 'session')} />
          </label>
          <p>Panes with the same name here share cookies and storage, and no others do. All of it is gone when the app closes, or when no pane has that name.</p>
        </div>
      </Fold>
    </div>
  </div>
</Bench>

<datalist id="sessions-{pane.id}">{#each sessions as name (name)}<option value={name}></option>{/each}</datalist>
<datalist id="languages-{pane.id}">{#each LANGUAGES as { code, name } (code)}<option value={code}>{name}</option>{/each}</datalist>
<datalist id="zones-{pane.id}">{#each ZONES as zone (zone)}<option value={zone}></option>{/each}</datalist>
<datalist id="places-{pane.id}">{#each PLACES as { name, at } (at)}<option value={at}>{name}</option>{/each}</datalist>

<style>
  .all {
    flex: 1;
    min-height: 0;
    overflow: auto;
  }

  .fields {
    display: grid;
    gap: 10px;
  }

  .size {
    padding: 14px 20px;
    border-block-end: 1px solid var(--line);
  }

  .does {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }

  label {
    display: grid;
    grid-template-columns: 96px minmax(0, 320px);
    align-items: center;
  }

  .check {
    grid-template-columns: auto 1fr;
    gap: 8px;
  }

  input[type='number'] {
    font-family: var(--code);
    font-size: var(--small);
  }

  input[type='number'],
  input[list],
  select {
    min-width: 0;
  }

  p {
    max-width: 60ch;
    color: var(--quiet);
  }

  /* With the width of the bottom, the groups are beside each other. */
  @container bench (min-width: 900px) {
    .groups {
      columns: 2;
      column-gap: 0;
    }

    .groups > :global(*) {
      break-inside: avoid;
    }
  }
</style>
