<script lang="ts">
  import type { Pane } from '../../bindings/github.com/risadams/panesthesia/internal/panes'

  interface Props {
    pane: Pane
    change: (wanted: Pane) => Promise<void>
  }

  const { pane, change }: Props = $props()

  let panel: HTMLDetailsElement
  const name = $derived(`${pane.width} by ${pane.height}`)

  // Go's limits (internal/panes/emulate.go).
  const LEAST = 200
  const MOST = 4000

  async function set(event: Event, key: 'width' | 'height' | 'touch' | 'scheme' | 'motion' | 'agent') {
    const field = event.currentTarget as HTMLInputElement
    if (!field.checkValidity()) return void field.reportValidity()
    const value = { checkbox: field.checked, number: field.valueAsNumber }[field.type] ?? field.value
    await change({ ...pane, [key]: value })
    // If it couldn't be changed, the field says what still is.
    if (field.type === 'checkbox') field.checked = Boolean(pane[key])
    else field.value = String(pane[key])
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

<details bind:this={panel}>
  <summary aria-label="Settings of the {name} pane">Settings</summary>
  <div>
    <label>
      Width
      <input type="number" min={LEAST} max={MOST} required value={pane.width} onchange={(event) => set(event, 'width')} />
    </label>
    <label>
      Height
      <input type="number" min={LEAST} max={MOST} required value={pane.height} onchange={(event) => set(event, 'height')} />
    </label>
    <button type="button" onclick={() => void change({ ...pane, width: pane.height, height: pane.width })}>Turn on its side</button>
    <label class="check">
      <input type="checkbox" checked={pane.touch} onchange={(event) => set(event, 'touch')} />
      Touch screen
    </label>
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
      Says it is
      <select value={pane.agent} onchange={(event) => set(event, 'agent')}>
        <option value="">Chrome or Edge, as installed</option>
        <option value="iphone">Safari on an iPhone</option>
        <option value="safari">Safari on an iPad or a Mac</option>
        <option value="android">Chrome on Android</option>
      </select>
    </label>
    <p>Changing the touch screen or the browser loads the page again. Every pane is drawn by Chromium, whatever it says it is.</p>
  </div>
</details>

<style>
  summary {
    border-radius: 2px;
    cursor: default;
  }

  summary:hover {
    color: var(--ink);
  }

  div {
    position: absolute;
    z-index: 1;
    inset-block-start: 100%;
    inset-inline-start: 0;
    display: grid;
    gap: 10px;
    width: 300px;
    padding: 16px;
    border: 1px solid var(--edge);
    border-radius: 4px;
    background: var(--warm);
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

  p {
    color: var(--quiet);
  }
</style>
