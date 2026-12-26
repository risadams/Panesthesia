<!-- The addresses that were opened last and the sites that run on this computer, under the field for the next. The keys never leave that. -->
<script lang="ts">
  import type { Offer } from './recent'

  interface Props {
    offered: Offer[]
    /** Which of them the arrows are on, or -1. */
    at: number
    use: (address: string) => void
    clear: () => void
  }

  let { offered, at = $bindable(), use, clear }: Props = $props()

  /** A press here would take the keys from the field, which closes this before the press is over. */
  const stay = (event: Event) => event.preventDefault()
</script>

<!-- svelte-ignore a11y_no_static_element_interactions -->
<div class="recent" onmousedown={stay}>
  <div id="recent" role="listbox" aria-label="Addresses to open">
    {#each offered as { address, title, here }, i (address)}
      {#if here && !offered[i - 1]?.here}<p role="presentation">Running on this computer</p>{/if}
      <!-- svelte-ignore a11y_click_events_have_key_events -->
      <div id="recent-{i}" role="option" tabindex="-1" aria-selected={i === at} title={address} onpointermove={() => (at = i)} onclick={() => use(address)}>{address.replace(/^http:\/\//, '')}{#if title}<span>{title}</span>{/if}</div>
    {/each}
  </div>
  {#if offered.some(({ here }) => !here)}<button type="button" onclick={clear}>Clear the recent addresses</button>{/if}
</div>

<style>
  .recent {
    position: absolute;
    z-index: 7;
    inset-block-start: calc(100% + 4px);
    inset-inline: -1px;
    padding: 6px;
    border: var(--stroke) solid var(--edge);
    border-radius: var(--corner-large);
    background: var(--paper);
  }

  [role='option'] {
    padding: 6px 12px;
    overflow: hidden;
    border-radius: var(--corner);
    font: 400 14px/20px var(--code);
    text-overflow: ellipsis;
    white-space: nowrap;
    cursor: pointer;
  }

  span {
    margin-inline-start: 16px;
    color: var(--quiet);
    font-family: var(--reading);
  }

  p {
    margin: 0;
    padding: 6px 12px 2px;
    color: var(--quiet);
    font-size: var(--small);
    line-height: 20px;
  }

  [aria-selected='true'] span {
    color: inherit;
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
