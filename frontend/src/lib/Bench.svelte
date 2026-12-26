<!-- The one panel that every tool opens in, at the right or at the bottom. -->
<script module lang="ts">
  import { innerHeight, innerWidth } from 'svelte/reactivity/window'

  /** The parts of a tool, which take the place of each other. */
  export interface Tabs {
    tool: string
    label: string
    names: string[]
    /** The one that shows, if the title isn't its name. */
    on?: string
    /** How many of something each has, if it's worth saying. */
    counts?: Record<string, number>
    turn: (to: string) => void
  }

  // The least of it that is of use, and what the rest of the window needs: above it, or beside it.
  const TALL = { least: 160, rest: 300 }
  const WIDE = { least: 352, rest: 72 + 360 }
  // Its lists are wide.
  const LOW = 'Debug'

  type Side = 'bottom' | 'right'
  /** Where each tool was left, and as large as it was left there. */
  type Kept = Record<string, { side?: Side; bottom?: number; right?: number }>
  const KEPT = 'panel'
  function read(): Kept {
    try {
      return Object(JSON.parse(localStorage.getItem(KEPT) ?? '{}'))
    } catch {
      return {} // It is as good as none.
    }
  }
  const kept = $state(read())
  function keep(tool: string, what: Kept[string]) {
    kept[tool] = { ...kept[tool], ...what }
    localStorage.setItem(KEPT, JSON.stringify(kept))
  }

  /** Whether there is no room for it beside the panes, wherever it was pinned. */
  export const cramped = () => (innerWidth.current ?? Infinity) < WIDE.least + WIDE.rest
  export const atRight = (tool: string) => !cramped() && (kept[tool]?.side ?? (tool === LOW ? 'bottom' : 'right')) === 'right'
  export const pin = (tool: string, side: Side) => keep(tool, { side })
</script>

<script lang="ts">
  import type { Snippet } from 'svelte'
  import Icon from './Icon.svelte'

  interface Props {
    title: string
    /** What stands at its top, if that isn't the name of the tool, and a size beside it. */
    heading?: string
    number?: string
    /** What it is about, beside the title. */
    about: string
    tabs?: Tabs
    /** What can be done to it, at the other end. */
    controls?: Snippet
    /** The one thing it is mostly for, beside its name. */
    lead?: Snippet
    children: Snippet
    close: () => void
  }

  const { title, heading, number, about, tabs, controls, lead, children, close }: Props = $props()

  const tool = $derived(tabs?.tool ?? title)
  const right = $derived(atRight(tool))
  const limits = $derived(right ? WIDE : TALL)
  const span = $derived((right ? innerWidth.current : innerHeight.current) ?? 0)
  const most = $derived(Math.max(limits.least, span - limits.rest))
  const usual = $derived(right ? (tool === LOW ? Math.min(640, span * 0.4) : 400) : Math.min(380, span * 0.45))
  const size = $derived(Math.min(most, Number(kept[tool]?.[right ? 'right' : 'bottom']) || usual))

  function resize(to: number) {
    keep(tool, { [right ? 'right' : 'bottom']: Math.round(Math.min(most, Math.max(limits.least, to))) })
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
    aria-label={right ? 'How wide' : 'How tall'}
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
    <h2 title={about}>{heading ?? tool}{#if number}<span class="number">{number}</span>{/if}</h2>
    {#if tabs}
      <div class="parts" role="group" aria-label={tabs.label}>
        {#each tabs.names as name (name)}
          <button aria-pressed={name === (tabs.on ?? title)} onclick={() => tabs.turn(name)}>{name}{#if tabs.counts?.[name]}<span class="number" aria-hidden="true">{tabs.counts[name]}</span>{/if}</button>
        {/each}
      </div>
    {/if}
    <span class="about" title={about}>{about}</span>
    {#if controls}<div class="controls">{@render controls()}</div>{/if}
    <div class="ends">
      {@render lead?.()}
      {#if !cramped()}
        <button class="icon" aria-label={right ? 'Pin to the bottom' : 'Pin to the right'} title={right ? 'Pin to the bottom' : 'Pin to the right'} onclick={() => pin(tool, right ? 'bottom' : 'right')}
          ><Icon name={right ? 'bottom' : 'right'} /></button
        >
      {/if}
      <button class="icon" aria-label="Close" title="Close" onclick={close}><Icon name="close" /></button>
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
    grid-row: 3;
    flex-direction: column;
    min-height: 0;
    border-block-start: 1px solid var(--edge);
    background: var(--paper);
    /* What is in it goes by how wide it is, and not by the window. */
    container: bench / inline-size;
  }

  .right {
    grid-column: 3;
    grid-row: 2;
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
    background: var(--warm);
    white-space: nowrap;
  }

  h2 {
    flex: none;
  }

  h2 .number {
    margin-inline-start: 8px;
  }

  .about {
    flex: 1 1 0;
    min-width: 0;
    overflow: hidden;
    color: var(--quiet);
    text-overflow: ellipsis;
  }

  .parts {
    display: flex;
    flex: none;
    gap: 16px;
    align-self: stretch;
  }

  .parts button {
    display: flex;
    gap: 6px;
    align-items: center;
    padding: 0;
    border: 0;
    border-radius: 0;
    background: none;
    box-shadow: none;
    color: var(--quiet);
  }

  .parts button:hover {
    color: var(--ink);
  }

  .parts [aria-pressed='true'] {
    box-shadow: inset 0 -3px var(--accent);
    color: var(--ink);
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
    flex: 0 1 auto;
    min-width: 0;
    align-items: center;
    gap: 12px;
  }

  .ends {
    display: flex;
    gap: 4px;
    align-items: center;
    flex: none;
    margin-inline-start: auto;
  }

  .controls > :global(*) {
    flex: none;
  }

  /* These give way first, so that what closes the panel is always there. */
  .controls > :global(input[type='search']) {
    flex: 0 1 160px;
    min-width: 72px;
  }

  .controls > :global(select) {
    flex: 0 1 auto;
    min-width: 88px;
  }

  /* With less room, the parts have a line of their own, and so has what can be done. */
  @container bench (max-width: 1080px) {
    header {
      box-sizing: border-box;
      flex-wrap: wrap;
      gap: 0 16px;
      height: auto;
      min-height: 48px;
      padding-block-start: 6px;
    }

    .ends {
      min-height: 36px;
    }

    .parts {
      flex: 1 0 100%;
      order: 1;
      min-height: 36px;
      overflow-x: auto;
      scrollbar-width: none;
    }

    .controls {
      flex: 1 0 100%;
      flex-wrap: wrap;
      order: 2;
      gap: 8px 12px;
      padding-block: 6px 8px;
    }

    .parts ~ .controls {
      margin-inline: -20px -12px;
      padding-inline: 20px 12px;
      border-block-start: 1px solid var(--line);
    }
  }

  /* What it is about is still read out, and there where the pointer rests on its name. */
  @container bench (max-width: 560px) {
    .about {
      position: absolute;
      clip-path: inset(50%);
    }
  }
</style>
