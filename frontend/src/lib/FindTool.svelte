<script lang="ts">
  import { find, type Tool } from './find'

  const { tools, close }: { tools: Tool[]; close: () => void } = $props()

  let query = $state('')
  let at = $state(0)
  let dialog: HTMLDialogElement
  const found = $derived(find(tools, query))

  // The dialog says that it has closed a moment later than it does, when it may be wanted again.
  let over = false
  function done() {
    if (!over) close()
    over = true
  }

  function take(tool: Tool | undefined) {
    if (!tool) return
    // Closing gives the keys back to where they were, and the tool may want them somewhere else.
    dialog.close()
    done()
    tool.go()
  }

  function keys(event: KeyboardEvent) {
    const to = { ArrowDown: at + 1, ArrowUp: at - 1, PageDown: Math.min(at + 8, found.length - 1), PageUp: Math.max(at - 8, 0) }[event.key]
    if (to === undefined || found.length === 0) return
    event.preventDefault()
    at = (to + found.length) % found.length
    document.getElementById(`tool-${at}`)?.scrollIntoView({ block: 'nearest' })
  }

  function open(element: HTMLDialogElement) {
    element.showModal()
  }
</script>

<!-- A press beside it is on the dialog itself, because the form fills it. -->
<dialog aria-label="Find a tool" bind:this={dialog} onclose={done} onpointerdown={(event) => event.target === dialog && dialog.close()} {@attach open}>
  <form
    onsubmit={(event) => {
      event.preventDefault()
      take(found[at])
    }}
  >
    <input
      role="combobox"
      aria-label="Find a tool"
      aria-expanded="true"
      aria-controls="tools"
      aria-autocomplete="list"
      aria-activedescendant={found.length > 0 ? `tool-${at}` : undefined}
      placeholder="What do you want to do?"
      autocomplete="off"
      spellcheck="false"
      bind:value={query}
      oninput={() => (at = 0)}
      onkeydown={keys}
    />
    <div id="tools" role="listbox" aria-label="Tools">
      {#each found as tool, i (tool)}
        <!-- The keys never leave the field, so these have none of their own. -->
        <!-- svelte-ignore a11y_click_events_have_key_events -->
        <div id="tool-{i}" role="option" tabindex="-1" aria-selected={i === at} onpointermove={() => (at = i)} onclick={() => take(tool)}>
          {tool.name}
          {#if tool.at}<span class="number">{tool.at}</span>{/if}
        </div>
      {/each}
    </div>
    {#if found.length === 0}<p role="status">Nothing is called that. Try "add", "dark" or "zoom".</p>{/if}
  </form>
</dialog>

<style>
  dialog {
    box-sizing: border-box;
    width: min(560px, calc(100% - 48px));
    margin: 72px auto auto;
    padding: 0;
    border: var(--stroke) solid var(--edge);
    border-radius: var(--corner-large);
    background: var(--paper);
    color: var(--ink);
  }

  dialog::backdrop {
    background: rgb(20 16 14 / 45%);
  }

  form {
    padding: 12px;
  }

  input {
    box-sizing: border-box;
    width: 100%;
    height: 44px;
  }

  [role='listbox'] {
    max-height: min(420px, calc(100vh - 240px));
    margin-block-start: 8px;
    overflow: auto;
  }

  [role='option'] {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    padding: 6px 12px;
    border-radius: var(--corner);
    cursor: pointer;
  }

  [aria-selected='true'] {
    background: var(--ink);
    color: var(--paper);
  }

  [aria-selected='true'] .number {
    color: inherit;
  }

  p {
    margin: 12px;
  }
</style>
