<!-- What a text field on the page suggests. The typing goes on meanwhile, so it never has focus. -->
<script lang="ts">
  import type { Ask } from '../../bindings/github.com/risadams/panesthesia/internal/panes'

  interface Props {
    ask: Ask
    zoom: number
    /** The one the arrow keys are on, or -1. */
    at: number
    choose: (text: string) => void
  }

  const { ask, zoom, at, choose }: Props = $props()

  // The one the arrows are on may be out of sight.
  function follow(element: HTMLElement) {
    $effect(() => {
      element.children[at]?.scrollIntoView({ block: 'nearest' })
    })
  }
</script>

<ul
  {@attach follow}
  role="listbox"
  aria-label="Suggestions"
  style:left="{ask.x * zoom}px"
  style:top="{(ask.y + ask.height) * zoom}px"
  style:min-width="{ask.width * zoom}px"
>
  {#each ask.options ?? [] as { label, group }, i (i)}
    <!-- Pressing one must not take focus from what is typed. -->
    <li role="option" aria-selected={i === at} onpointerdown={(event) => (event.preventDefault(), choose(label))}>
      {label} {#if group}<small>{group}</small>{/if}
    </li>
  {/each}
</ul>

<style>
  ul {
    position: absolute;
    z-index: 1;
    max-width: 24rem;
    max-height: 16rem;
    margin: 0;
    padding: 0;
    overflow: auto;
    border: var(--stroke) solid var(--edge);
    border-radius: var(--corner);
    background: var(--paper);
    color: var(--ink);
    list-style: none;
  }

  li {
    display: flex;
    justify-content: space-between;
    gap: 16px;
    padding: 4px 10px;
    cursor: default;
  }

  li:hover {
    background: var(--warm);
  }

  li[aria-selected='true'] {
    background: var(--accent);
    color: var(--on-accent);
  }

  li[aria-selected='true'] small {
    color: inherit;
  }
</style>
