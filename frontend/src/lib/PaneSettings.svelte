<script lang="ts">
  import Icon from './Icon.svelte'
  import type { Pane } from '../../bindings/github.com/risadams/panesthesia/internal/panes'

  interface Props {
    pane: Pane
    /** Whether it does what the others do, and whether any do. */
    synced: boolean
    together: boolean
    change: (part: Partial<Pane>) => Promise<void>
  }

  let { pane, synced = $bindable(), together, change }: Props = $props()

  let panel: HTMLDetailsElement
  const name = $derived(`${pane.width} by ${pane.height}`)

  // Go's limits (internal/panes/emulate.go).
  const LEAST = 200
  const MOST = 4000

  async function set(event: Event, key: Exclude<keyof Pane, 'id'>) {
    const field = event.currentTarget as HTMLInputElement
    if (!field.checkValidity()) return void field.reportValidity()
    const value = { checkbox: field.checked, number: field.valueAsNumber }[field.type] ?? (key === 'density' ? Number(field.value) : field.value)
    await change({ [key]: value })
    // If it couldn't be changed, the field says what still is.
    if (field.type === 'checkbox') field.checked = Boolean(pane[key])
    else field.value = String(key === 'density' ? density : (pane[key] ?? ''))
  }

  // Zero is what a pane had that was kept from before they had one.
  const density = $derived(pane.density || 1)
  const DENSITIES = [1, 1.5, 2, 3, 4]

  const WISHES = [
    { key: 'forced', name: 'As with a contrast theme' },
    { key: 'opaque', name: 'Nothing seen through' },
    { key: 'saving', name: 'Less data' },
    { key: 'print', name: 'Laid out for print' },
  ] as const

  // It lies over the window rather than in the canvas, where an edge would cut it off.
  let place = $state({ x: 0, y: 0 })
  function open() {
    if (!panel.open) return
    const button = panel.getBoundingClientRect()
    const inside = panel.querySelector('div')!.getBoundingClientRect()
    place = {
      x: Math.max(8, Math.min(button.left, innerWidth - inside.width - 8)),
      y: Math.max(8, Math.min(button.bottom + 4, innerHeight - inside.height - 8)),
    }
  }

  function close(event: KeyboardEvent) {
    if (event.key !== 'Escape' || !panel.open || !panel.contains(document.activeElement)) return
    panel.open = false
    panel.querySelector('summary')?.focus()
  }

  // A click anywhere else puts it away, as it does a menu.
  function leave(event: Event) {
    if (panel.open && !panel.contains(event.target as Node)) panel.open = false
  }
</script>

<svelte:window onpointerdown={leave} onkeydown={close} />

<details bind:this={panel} ontoggle={open}>
  <summary aria-label="Settings of the {name} pane" title="Settings"><Icon name="settings" size={16} /></summary>
  <div style:left="{place.x}px" style:top="{place.y}px">
    <label>
      Width
      <input type="number" min={LEAST} max={MOST} required value={pane.width} onchange={(event) => set(event, 'width')} />
    </label>
    <label>
      Height
      <input type="number" min={LEAST} max={MOST} required value={pane.height} onchange={(event) => set(event, 'height')} />
    </label>
    <button type="button" onclick={() => void change({ width: pane.height, height: pane.width })}>Turn on its side</button>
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
    <h3>What the visitor asks for</h3>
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
    <h3>The browser</h3>
    <label>
      Says it is
      <select value={pane.agent} onchange={(event) => set(event, 'agent')}>
        <option value="">Chrome or Edge, as installed</option>
        <option value="iphone">Safari on an iPhone</option>
        <option value="safari">Safari on an iPad or a Mac</option>
        <option value="android">Chrome on Android</option>
      </select>
    </label>
    <label class="check">
      <input type="checkbox" bind:checked={synced} disabled={!together} aria-label="Move the {name} pane with the others" />
      Moves with the others
    </label>
    <p>Changing the density, the touch screen, the data or the browser loads the page again. Every pane is drawn by Chromium, whatever it says it is.</p>
  </div>
</details>

<style>
  summary {
    display: grid;
    place-items: center;
    width: 24px;
    height: 24px;
    border-radius: 4px;
    color: var(--quiet);
    cursor: default;
    list-style: none;
  }

  summary::-webkit-details-marker {
    display: none;
  }

  summary:hover {
    background: var(--deep);
    color: var(--ink);
  }

  div {
    position: fixed;
    z-index: 7;
    box-sizing: border-box;
    max-height: calc(100dvh - 16px);
    overflow: auto;
    display: grid;
    gap: 10px;
    width: 300px;
    padding: 16px;
    border: 1px solid var(--edge);
    border-radius: 4px;
    background: var(--paper);
    color: var(--ink);
    white-space: normal;
  }

  label {
    display: grid;
    grid-template-columns: 72px 1fr;
    align-items: center;
  }

  .check {
    grid-template-columns: auto 1fr;
    gap: 8px;
  }

  input[type='number'] {
    font-family: var(--code);
    font-size: 14px;
  }

  input[type='number'],
  select {
    min-width: 0;
  }

  h3 {
    margin-block-start: 4px;
    color: var(--teal);
  }

  p {
    color: var(--quiet);
  }
</style>
