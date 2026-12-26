<script module lang="ts">
  /** Other benches that take the place of this one. */
  export interface Tabs {
    label: string
    names: string[]
    turn: (to: string) => void
  }

  // The least of it that is of use, and what the rest of the window needs: above it, or beside it.
  const TALL = { least: 160, rest: 300, kept: 'bench' }
  const WIDE = { least: 352, rest: 72 + 360, kept: 'bench-width' }
  const SIDE = 'bench-side'

  // It is where it was left and as large as it was left there, whatever it shows.
  let side = $state(localStorage.getItem(SIDE) === 'right' ? 'right' : 'bottom')
  const wanted = $state({ bottom: Number(localStorage.getItem(TALL.kept)) || 0, right: Number(localStorage.getItem(WIDE.kept)) || 0 })

  export const tray = $state({
    /** How much of the window's width the panels beside the panes take. */
    beside: 0,
  })
  export const atRight = () => side === 'right'
  export function pin(to: 'bottom' | 'right') {
    side = to
    localStorage.setItem(SIDE, to)
  }
</script>

<script lang="ts">
  import type { Snippet } from 'svelte'
  import { innerHeight, innerWidth } from 'svelte/reactivity/window'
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

  const right = $derived(atRight())
  const limits = $derived(right ? WIDE : TALL)
  const span = $derived((right ? innerWidth.current : innerHeight.current) ?? 0)
  const most = $derived(Math.max(limits.least, span - limits.rest - (right ? tray.beside : 0)))
  const size = $derived(Math.min(most, wanted[right ? 'right' : 'bottom'] || (right ? Math.min(640, span * 0.4) : Math.min(380, span * 0.45))))

  function resize(to: number) {
    const now = Math.round(Math.min(most, Math.max(limits.least, to)))
    wanted[right ? 'right' : 'bottom'] = now
    localStorage.setItem(limits.kept, String(now))
  }

  const place = (event: PointerEvent) => (right ? event.clientX : event.clientY)
  let from: { at: number; size: number } | undefined
  function press(event: PointerEvent) {
    if (event.button !== 0) return
    ;(event.currentTarget as HTMLElement).setPointerCapture(event.pointerId)
    from = { at: place(event), size }
  }

  function keys(event: KeyboardEvent) {
    const steps: Record<string, number> = right ? { ArrowLeft: 20, ArrowRight: -20 } : { ArrowUp: 20, ArrowDown: -20 }
    const step = steps[event.key]
    if (!step) return
    event.preventDefault()
    resize(size + step)
  }
</script>

<section aria-label={title} class:right style:height={right ? undefined : `${size}px`} style:width={right ? `${size}px` : undefined}>
  <!-- One that is moved takes the keys, as a slider does. -->
  <!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
  <div
    class="edge"
    role="separator"
    tabindex="0"
    aria-label={right ? 'Width' : 'Height'}
    aria-orientation={right ? 'vertical' : 'horizontal'}
    aria-valuenow={Math.round(size)}
    aria-valuemin={limits.least}
    aria-valuemax={most}
    onpointerdown={press}
    onpointermove={(event) => from && resize(from.size + from.at - place(event))}
    onlostpointercapture={() => (from = undefined)}
    onkeydown={keys}
  ></div>
  <header>
    {#if tabs}
      <h2 class="spoken">{title}</h2>
      <div class="group" role="group" aria-label={tabs.label}>
        {#each tabs.names as name (name)}<button aria-pressed={name === title} onclick={() => tabs.turn(name)}>{name}</button>{/each}
      </div>
    {:else}
      <h2>{title}</h2>
    {/if}
    <span title={about}>{about}</span>
    {#if controls}<div class="controls">{@render controls()}</div>{/if}
    <div class="ends">
      <button class="icon" aria-label={right ? 'Pin to the bottom' : 'Pin to the right'} title={right ? 'Pin to the bottom' : 'Pin to the right'} onclick={() => pin(right ? 'bottom' : 'right')}
        ><Icon name={right ? 'bottom' : 'right'} /></button
      >
      <button class="icon close" aria-label="Close" title="Close" onclick={close}><Icon name="fold" /></button>
    </div>
  </header>
  {@render children()}
</section>

<style>
  section {
    position: relative;
    box-sizing: border-box;
    display: flex;
    grid-column: 2 / -1;
    grid-row: 4;
    flex-direction: column;
    min-height: 0;
    border-block-start: 1px solid var(--edge);
    background: var(--warm);
    /* What is in it goes by how wide it is, and not by the window. */
    container: bench / inline-size;
  }

  .right {
    grid-column: 3;
    grid-row: 3;
    border-block-start: 0;
    border-inline-start: 1px solid var(--edge);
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
    flex: 1 1 0;
    min-width: 0;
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

  .right .edge {
    inset: 0 auto 0 -4px;
    width: 8px;
    height: auto;
    cursor: ew-resize;
  }

  .edge:hover {
    background: var(--accent);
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
  }

  .ends {
    display: flex;
    flex: none;
    margin-inline-start: auto;
  }

  .right .close :global(svg) {
    rotate: -90deg;
  }

  .controls :global(input[type='search']) {
    width: 160px;
  }

  @container bench (max-width: 1020px) {
    header {
      flex-wrap: wrap;
      gap: 6px 16px;
      height: auto;
      box-sizing: border-box;
      min-height: 48px;
      padding-block: 6px;
    }

    .controls {
      flex: 1 0 100%;
      flex-wrap: wrap;
      order: 1;
      gap: 8px 12px;
      padding-inline-end: 8px;
    }
  }
</style>
