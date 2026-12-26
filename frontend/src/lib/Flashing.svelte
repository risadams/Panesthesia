<!-- What flashes in a pane, found by watching it. -->
<script lang="ts">
  import { Service as Panes, type Flashing, type Pane } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
  import Bench, { type Tabs } from './Bench.svelte'
  import { nameOf } from './devices'
  import { howOften, whatIsUnsure } from './flashing'

  interface Props {
    pane?: Pane
    /** Changes whenever its page does. */
    at: string
    tabs: Tabs
    /** Picks an element, and has every pane scroll to it. */
    show: (pane: number, layer: number) => void
    /** Runs something, and says what went wrong if it did. */
    attempt: (work: Promise<unknown>) => void
    close: () => void
  }

  const { pane, at, tabs, show, attempt, close }: Props = $props()

  const PROBLEMS: Record<string, string> = { unseen: "That pane isn't in sight, so it isn't drawn. Bring it into sight, then watch it again.", crashed: 'The page crashed.' }

  let found = $state.raw<Flashing & { pane: Pane; at: string }>()
  let watching = $state.raw<Pane>()
  async function watch(which: Pane) {
    watching = which
    const page = at
    try {
      found = { ...(await Panes.Flashes(which.id)), pane: which, at: page }
    } finally {
      watching = undefined
    }
  }
  const old = $derived(found !== undefined && pane?.id === found.pane.id && at !== found.at)
  const flashes = $derived(found?.flashes ?? [])
  const bad = $derived(flashes.filter((one) => one.bad).length)
</script>

<Bench title="Flashing" about="Whether anything flashes so fast that it could cause a seizure" {tabs} {close}>
  {#snippet controls()}
    <button class="main" disabled={!pane || !at.trim() || watching !== undefined} onclick={() => pane && attempt(watch(pane))}>{found ? 'Watch again' : 'Watch for 5 seconds'}</button>
  {/snippet}
  <div class="all">
    <p role="status">
      {#if watching}
        Watching the pane at {watching.width}, {nameOf(watching)}. Use its page meanwhile, or leave it be.
      {:else if !pane || !at.trim()}
        No page is open.
      {:else if !found}
        This watches the pane you used last for 5 seconds. Bring what moves into sight first: a video, a banner, or whatever a press sets off.
      {:else if found.problem}
        {PROBLEMS[found.problem] ?? "The page didn't answer in time."}
      {:else if bad > 0}
        <strong>{bad === 1 ? 'Something flashes' : `${bad} things flash`} too often.</strong> More than three times in a second can cause a seizure (WCAG 2.3.1). Slow it down, make it smaller, or have it start only when it's pressed.
      {:else if flashes.length > 0}
        <strong>Nothing flashes too often.</strong> What does flash is small, or slow enough.
      {:else}
        <strong>Nothing flashed.</strong> {found.rate === 0 ? 'The page stood still.' : ''}
      {/if}
      {#if old && !watching}The page has changed since.{/if}
    </p>
    {#if found && !found.problem && !watching}
      {#if flashes.length > 0}
        <ul aria-label="What flashes in the pane at {found.pane.width}">
          {#each flashes as one, i (i)}
            <li>
              <button disabled={one.layer === 0 || old} onclick={() => found && show(found.pane.id, one.layer)}>
                <b>{one.bad ? 'Too often' : 'Within bounds'}</b> <code>{one.name || 'part of the page'}</code>
                <span>{howOften(one)}</span>
                {#if one.text}<q>{one.text}</q>{/if}
              </button>
            </li>
          {/each}
        </ul>
      {/if}
      <h3>What this can't be sure of</h3>
      <ul class="unsure">
        {#each whatIsUnsure(found) as words (words)}<li>{words}</li>{/each}
      </ul>
    {/if}
  </div>
</Bench>

<style>
  .all {
    flex: 1;
    padding: 12px 20px;
    overflow: auto;
    background: var(--paper);
  }

  .all > * {
    max-width: 720px;
  }

  p,
  h3 {
    margin: 0 0 8px;
  }

  ul {
    margin: 0 0 12px;
    padding: 0;
    list-style: none;
  }

  .unsure {
    padding-inline-start: 20px;
    color: var(--quiet);
    font-size: var(--small);
    line-height: 20px;
    list-style: disc;
  }

  li button {
    width: 100%;
    height: auto;
    padding: 6px;
    border-color: transparent;
    background: none;
    font-weight: 400;
    text-align: start;
    white-space: normal;
  }

  li button:enabled:hover {
    background: var(--deep);
  }

  code {
    font: 400 12px/20px var(--code);
    overflow-wrap: anywhere;
  }

  span,
  q {
    display: block;
    color: var(--quiet);
    font-size: var(--small);
    line-height: 20px;
  }
</style>
