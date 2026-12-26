<!-- What the window asks or tells, over the canvas. It takes no focus, so whoever is typing goes on. -->
<script lang="ts">
  import type { Snippet } from 'svelte'

  interface Props {
    title?: string
    text: string
    /** An address that it is about, in full. */
    address?: string
    /** Whether something went wrong. */
    wrong?: boolean
    /** The buttons that answer it. */
    children: Snippet
  }

  const { title = '', text, address = '', wrong = false, children }: Props = $props()

  // It can come up right where someone is about to press. That press was meant for something else.
  let sudden = $state(true)
  $effect(() => {
    const timer = setTimeout(() => (sudden = false), 700)
    return () => clearTimeout(timer)
  })
</script>

<section class="card" role="alert">
  {#if title}<h2>{title}</h2>{/if}
  <p class:wrong>{text}</p>
  {#if address}<code>{address}</code>{/if}
  <fieldset disabled={sudden}>{@render children()}</fieldset>
</section>

<style>
  section {
    display: grid;
    gap: 8px;
    padding: 16px 18px;
    border: var(--stroke) solid var(--edge);
    border-radius: var(--corner);
    background: var(--paper);
    box-shadow: 0 10px 36px #0004;
    pointer-events: auto;
  }

  p,
  code {
    overflow-wrap: anywhere;
  }

  code {
    max-height: 6lh;
    overflow: auto;
  }

  .wrong {
    color: var(--wrong);
  }

  fieldset {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    justify-content: flex-end;
    margin: 6px 0 0;
    padding: 0;
    border: 0;
  }
</style>
