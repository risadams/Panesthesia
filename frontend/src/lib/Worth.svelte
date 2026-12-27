<!-- What one pane or several have in a place: one answer, or each with the panes it is from. -->
<script lang="ts">
  import type { Pane } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
  import { nameOf } from './devices'
  import { answers, type One } from './values'

  interface Props {
    ones: One[]
    panes: Pane[]
    /** Whether what is in it is named too. */
    deep?: boolean
    /** Whether objects that differ are one, with a mark for what does. */
    merge?: boolean
  }

  const { ones, panes, deep = true, merge = true }: Props = $props()
  /** Real ones, so that a value and a size aren't read or copied as one number. */
  const SPACE = ' '
  const all = $derived(answers(ones, { deep, merge }))
</script>

{#each all as { parts, panes: from }, i (i)}
  <span class:one={from.length === 0} class="answer">{#each parts as { text, as }, n (n)}<span class="part {as ?? ''}">{text}</span>{/each}{#each from as id (id)}{@const pane = panes.find((pane) => pane.id === id)}{#if pane}{SPACE}<span class="at" title={nameOf(pane)}>{pane.width}</span>{/if}{/each}</span>{SPACE}
{/each}

<style>
  .answer:not(.one) {
    display: inline-block;
    max-width: 100%;
    margin-inline-end: 8px;
  }

  .text {
    color: var(--good);
  }

  .number,
  .element {
    color: var(--still);
    font: inherit;
  }

  .word,
  .name {
    color: var(--named);
  }

  .quiet {
    color: var(--quiet);
  }

  .wrong {
    color: var(--wrong);
  }

  .differs {
    padding: 1px 4px;
    border: 1px solid var(--line);
    border-radius: var(--corner);
    background: var(--deep);
    color: var(--ink);
    font-size: 12px;
  }

  .at {
    padding: 0 5px;
    border: 1px solid var(--edge);
    border-radius: var(--corner);
    color: var(--quiet);
    font-size: 11px;
    white-space: nowrap;
  }
</style>
