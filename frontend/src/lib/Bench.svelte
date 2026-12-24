<script lang="ts">
  import type { Snippet } from 'svelte'
  import Icon from './Icon.svelte'

  interface Props {
    title: string
    /** What it is about, beside the title. */
    about: string
    /** What can be done to it, at the other end. */
    controls?: Snippet
    children: Snippet
    close: () => void
  }

  const { title, about, controls, children, close }: Props = $props()
</script>

<section aria-label={title}>
  <header>
    <h2>{title}</h2>
    <span>{about}</span>
    <div>
      {@render controls?.()}
      <button class="icon" aria-label="Close" title="Close" onclick={close}><Icon name="fold" /></button>
    </div>
  </header>
  {@render children()}
</section>

<style>
  section {
    display: flex;
    grid-column: 2;
    grid-row: 4;
    flex-direction: column;
    height: min(380px, 45dvh);
    border-block-start: 1px solid var(--edge);
    background: var(--warm);
  }

  header {
    display: flex;
    flex: none;
    align-items: center;
    gap: 16px;
    height: 48px;
    padding-inline: 20px 12px;
    border-block-end: 1px solid var(--line);
    white-space: nowrap;
  }

  span {
    overflow: hidden;
    color: var(--quiet);
    text-overflow: ellipsis;
  }

  div {
    display: flex;
    flex: none;
    align-items: center;
    gap: 12px;
    margin-inline-start: auto;
  }
</style>
