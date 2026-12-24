<script module lang="ts">
  /** Other benches that take the place of this one. */
  export interface Tabs {
    names: string[]
    turn: (to: string) => void
  }

  const LEAST = 160
  /** What the rest of the window needs. */
  const REST = 300
  const KEPT = 'bench'

  // It is as tall as it was left, whatever it shows.
  let wanted = $state(Number(localStorage.getItem(KEPT)) || 0)
</script>

<script lang="ts">
  import type { Snippet } from 'svelte'
  import { innerHeight } from 'svelte/reactivity/window'
  import Icon from './Icon.svelte'

  interface Props {
    title: string
    /** What it is about, beside the title. */
    about: string
    tabs?: Tabs
    /** What can be done to it, at the other end. */
    controls?: Snippet
    children: Snippet
    close: () => void
  }

  const { title, about, tabs, controls, children, close }: Props = $props()

  const most = $derived(Math.max(LEAST, (innerHeight.current ?? 0) - REST))
  const height = $derived(Math.min(most, wanted || Math.min(380, (innerHeight.current ?? 0) * 0.45)))

  function resize(to: number) {
    wanted = Math.round(Math.min(most, Math.max(LEAST, to)))
    localStorage.setItem(KEPT, String(wanted))
  }

  let from: { y: number; height: number } | undefined
  function press(event: PointerEvent) {
    if (event.button !== 0) return
    ;(event.currentTarget as HTMLElement).setPointerCapture(event.pointerId)
    from = { y: event.clientY, height }
  }

  function keys(event: KeyboardEvent) {
    const step = { ArrowUp: 20, ArrowDown: -20 }[event.key]
    if (!step) return
    event.preventDefault()
    resize(height + step)
  }
</script>

<section aria-label={title} style:height="{height}px">
  <!-- One that is moved takes the keys, as a slider does. -->
  <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
  <div
    class="edge"
    role="separator"
    tabindex="0"
    aria-label="Height"
    aria-orientation="horizontal"
    aria-valuenow={Math.round(height)}
    aria-valuemin={LEAST}
    aria-valuemax={most}
    onpointerdown={press}
    onpointermove={(event) => from && resize(from.height + from.y - event.clientY)}
    onlostpointercapture={() => (from = undefined)}
    onkeydown={keys}
  ></div>
  <header>
    {#if tabs}
      <h2 class="spoken">{title}</h2>
      <div class="group" role="group" aria-label="Debug shows">
        {#each tabs.names as name (name)}<button aria-pressed={name === title} onclick={() => tabs.turn(name)}>{name}</button>{/each}
      </div>
    {:else}
      <h2>{title}</h2>
    {/if}
    <span>{about}</span>
    <div class="controls">
      {@render controls?.()}
      <button class="icon" aria-label="Close" title="Close" onclick={close}><Icon name="fold" /></button>
    </div>
  </header>
  {@render children()}
</section>

<style>
  section {
    position: relative;
    box-sizing: border-box;
    display: flex;
    grid-column: 2;
    grid-row: 4;
    flex-direction: column;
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

  .spoken {
    position: absolute;
    clip-path: inset(50%);
  }

  span {
    overflow: hidden;
    color: var(--quiet);
    text-overflow: ellipsis;
  }

  .edge {
    position: absolute;
    z-index: 1;
    inset: -4px 0 auto;
    height: 8px;
    cursor: ns-resize;
    touch-action: none;
  }

  .edge:hover {
    background: var(--rose);
    opacity: 0.4;
  }

  .edge:focus-visible {
    outline-offset: -2px;
  }

  .controls {
    display: flex;
    flex: none;
    align-items: center;
    gap: 12px;
    margin-inline-start: auto;
  }
</style>
