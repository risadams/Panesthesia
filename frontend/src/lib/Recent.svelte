<!-- The addresses that were opened last, under the field for the next. The keys never leave that. -->
<script lang="ts">
  interface Props {
    addresses: string[]
    /** Which of them the arrows are on, or -1. */
    at: number
    use: (address: string) => void
    clear: () => void
  }

  let { addresses, at = $bindable(), use, clear }: Props = $props()

  /** A press here would take the keys from the field, which closes this before the press is over. */
  const stay = (event: Event) => event.preventDefault()
</script>

<!-- svelte-ignore a11y_no_static_element_interactions -->
<div class="recent" onmousedown={stay}>
  <div id="recent" role="listbox" aria-label="Recent addresses">
    {#each addresses as address, i (address)}
      <!-- svelte-ignore a11y_click_events_have_key_events -->
      <div id="recent-{i}" role="option" tabindex="-1" aria-selected={i === at} title={address} onpointermove={() => (at = i)} onclick={() => use(address)}>{address.replace(/^http:\/\//, '')}</div>
    {/each}
  </div>
  <button type="button" onclick={clear}>Clear the recent addresses</button>
</div>

<style>
  .recent {
    position: absolute;
    z-index: 7;
    inset-block-start: calc(100% + 4px);
    inset-inline: -1px;
    padding: 6px;
    border: 1px solid var(--edge);
    border-radius: 6px;
    background: var(--paper);
  }

  [role='option'] {
    padding: 6px 12px;
    overflow: hidden;
    border-radius: 4px;
    font: 400 14px/20px var(--code);
    text-overflow: ellipsis;
    white-space: nowrap;
    cursor: pointer;
  }

  [aria-selected='true'] {
    background: var(--ink);
    color: var(--paper);
  }

  button {
    margin-block-start: 6px;
    border-color: transparent;
    background: none;
    color: var(--quiet);
  }
</style>
