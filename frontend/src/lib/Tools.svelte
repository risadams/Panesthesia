<!-- The browser's own DevTools, for one pane at a time. -->
<script module lang="ts">
  import { Service as Panes } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
  import { newestOnly } from './input'

  interface Wanted {
    id: number
    width: number
    height: number
    dark: boolean
    opened: () => void
    failed: () => void
  }

  // One at a time for the whole window. A bench that closes as another opens could otherwise close
  // what the other has opened.
  const want = newestOnly(async (wanted: Wanted | undefined) => {
    if (!wanted) return Panes.CloseTools()
    const { id, width, height, dark, opened, failed } = wanted
    await Panes.Tools(id, width, height, dark).then(opened, failed)
  })
</script>

<script lang="ts">
  import { untrack } from 'svelte'
  import type { Ask, Pane } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
  import Bench, { type Tabs } from './Bench.svelte'
  import type { Picture } from './frames'
  import Glass from './Glass.svelte'
  import { density as screenDensity } from './size.svelte'
  import { isDark } from './theme.svelte'

  interface Props {
    /** The panes that they can be for. */
    panes: Pane[]
    /** The one that they are for. */
    pane?: Pane
    turn: (id: number) => void
    pictures: (show: (picture: Picture) => void) => () => void
    ask?: Ask
    answered: () => void
    tip: string
    tabs: Tabs
    close: () => void
  }

  const { panes, pane, turn, tabs, pictures, ask, answered, tip, close }: Props = $props()

  // They fill the bench, and a page is as large as a whole number of its own pixels.
  let across = $state(0)
  let down = $state(0)
  const density = $derived(screenDensity())
  const page = $derived({ width: Math.floor(across), height: Math.floor(down) })
  const pixels = $derived({ width: Math.round(page.width * density), height: Math.round(page.height * density) })
  const roomy = $derived(across > 0 && down > 0)

  const id = $derived(pane?.id)
  /** The pane that they are open for. */
  let open = $state<number>()
  let failed = $state<number>()

  $effect(() => {
    const [of, dark] = [id, isDark()]
    if (!roomy) return
    failed = undefined
    if (!of) return want(undefined)
    want({ ...untrack(() => page), id: of, dark, opened: () => (open = of), failed: () => (failed = of) })
  })
  $effect(() => () => want(undefined))
</script>

<Bench title="DevTools" about="The browser's own, for one pane at a time" {tabs} {close}>
  {#snippet controls()}
    <div class="group" role="group" aria-label="DevTools are for">
      {#each panes as { id: one, width, height } (one)}
        <button aria-pressed={one === id} aria-label="The {width} by {height} pane" onclick={() => turn(one)}>{width}</button>
      {/each}
    </div>
  {/snippet}
  <div class="room" bind:clientWidth={across} bind:clientHeight={down}>
    {#if !id}
      <p>There is no pane to look into.</p>
    {:else if failed === id}
      <p>The browser didn't open them. Close this and try again.</p>
    {:else if open === id && roomy}
      {#key id}
        <div class="drawn" style:width="{page.width}px">
          <Glass {page} {pixels} {density} label="DevTools for the {pane?.width} by {pane?.height} pane" typed="DevTools" {pictures} show={Panes.ShowTools} input={Panes.UseTools} {ask} {answered} {tip} />
        </div>
      {/key}
    {:else}
      <p>Opening DevTools</p>
    {/if}
  </div>
</Bench>

<style>
  .room {
    flex: 1;
    min-height: 0;
    overflow: hidden;
    background: var(--paper);
  }

  p {
    padding: 8px 20px;
  }
</style>
