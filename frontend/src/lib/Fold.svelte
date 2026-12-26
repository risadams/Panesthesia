<!-- A part of a panel that folds, and says what is in it while it is closed. -->
<script module lang="ts">
  // Each stays as it was left, wherever it shows again.
  const KEPT = 'folds'
  function read(): Record<string, boolean> {
    try {
      return Object(JSON.parse(localStorage.getItem(KEPT) ?? '{}'))
    } catch {
      return {} // It is as good as none.
    }
  }
  const folds = $state(read())
</script>

<script lang="ts">
  import type { Snippet } from 'svelte'
  import Icon from './Icon.svelte'

  interface Props {
    name: string
    /** What is in it, in a few words. */
    says?: string
    /** Whether that is a fault. */
    wrong?: boolean
    /** Whether it is open until it is closed. */
    open?: boolean
    children: Snippet
  }

  const { name, says = '', wrong = false, open = false, children }: Props = $props()

  const unfolded = $derived(folds[name] ?? open)
  function turn(now: boolean) {
    if (now === unfolded) return
    folds[name] = now
    localStorage.setItem(KEPT, JSON.stringify(folds))
  }
</script>

<section aria-label={name}>
  <details open={unfolded} ontoggle={({ currentTarget }) => turn(currentTarget.open)}>
    <summary><i><Icon name="fold" size={14} /></i><b>{name}</b><span class:wrong title={says}>{says}</span></summary>
    <div>{@render children()}</div>
  </details>
</section>

<style>
  section {
    border-block-end: 1px solid var(--line);
  }

  summary {
    display: flex;
    gap: 8px;
    align-items: center;
    min-height: 40px;
    padding-inline: 14px 20px;
    cursor: default;
    list-style: none;
  }

  summary::-webkit-details-marker {
    display: none;
  }

  summary:hover {
    background: var(--deep);
  }

  summary:focus-visible {
    outline-offset: -2px;
  }

  i {
    display: grid;
    flex: none;
    rotate: -90deg;
  }

  [open] i {
    rotate: none;
  }

  b {
    flex: none;
    font-weight: 500;
  }

  span {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    color: var(--quiet);
    font-size: var(--small);
    text-align: end;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .wrong {
    color: var(--wrong);
  }

  div {
    padding: 2px 20px 14px;
  }
</style>
