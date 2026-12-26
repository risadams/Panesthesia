<!-- An element of the pages: what it is, where it is, and what is changed and said about it. -->
<script module lang="ts">
  export const BUILD = ['Element', 'Layers', 'Colours', 'Changes', 'Notes'] as const
  export type Building = (typeof BUILD)[number]
</script>

<script lang="ts">
  import type { ComponentProps } from 'svelte'
  import Bench from './Bench.svelte'
  import Changes from './Changes.svelte'
  import Colours from './Colours.svelte'
  import Icon from './Icon.svelte'
  import Inspector from './Inspector.svelte'
  import Notes from './Notes.svelte'
  import Tree from './Tree.svelte'

  interface Props extends ComponentProps<typeof Inspector> {
    part: Building
    turn: (part: Building) => void
    aim: (on: boolean) => void
    /** Which colour the next press takes, if it takes one. */
    taking: number | undefined
    take: (which: number | undefined) => void
    /** Shows where an element of the pane that is used is, or nothing. */
    point: (id: number, layer: number | undefined) => void
    /** The address of the page that is open. */
    at: string
    /** Picks what a note is about. */
    showNoted: (note: number) => Promise<unknown>
    visit: (address: string) => void
    close: () => void
  }

  const { part, turn, aim, taking, take, point, at, showNoted, visit, close, ...rest }: Props = $props()

  const ABOUT: Record<Building, string> = {
    Element: 'What is picked, as it is in every pane',
    Layers: 'What the page is made of',
    Colours: 'What is on the pages, and how well it stands out',
    Changes: 'What is tried in the panes, and in no file',
    Notes: 'For your agent, or for you',
  }
  const pane = $derived(rest.panes.find(({ id }) => id === rest.used) ?? rest.panes[0])
  // Where what is picked shows. What isn't in the pane that is used may be in another.
  const there = $derived((rest.element?.shapes ?? []).filter(({ pane, problem }) => !problem && rest.panes.some(({ id }) => id === pane)).map(({ pane }) => pane))
  const tabs = $derived({
    tool: 'Build',
    label: 'Build shows',
    names: [...BUILD],
    counts: { Changes: rest.changes.length },
    turn: (to: string) => turn(BUILD.find((name) => name === to) ?? 'Element'),
  })
  const aims = $derived(rest.aiming && taking === undefined)
</script>

<Bench title={part} about={ABOUT[part]} {tabs} {close}>
  {#snippet lead()}
    <button class="pick" aria-pressed={aims} onclick={() => aim(!aims)}><Icon name="pick" size={16} />Pick an element</button>
  {/snippet}
  {#if part === 'Element'}
    <Inspector {...rest} aiming={aims} />
  {:else if part === 'Layers' && pane}
    <Tree {pane} picks={rest.picks} point={(layer) => point(pane.id, layer)} pick={(layer) => rest.show(pane.id, layer)} />
  {:else}
    <div class="scroll">
      {#if part === 'Colours'}
        <Colours {taking} {take} attempt={rest.attempt} />
      {:else if part === 'Changes'}
        <Changes panes={rest.panes} changes={rest.changes} attempt={rest.attempt} />
      {:else if part === 'Notes'}
        <Notes pane={there.find((id) => id === rest.used) ?? there[0]} name={rest.element?.name ?? ''} {at} show={showNoted} {visit} attempt={rest.attempt} />
      {/if}
    </div>
  {/if}
</Bench>

<style>
  .pick {
    display: flex;
    margin-inline-end: 4px;
    gap: 6px;
    align-items: center;
  }

  .pick[aria-pressed='true'] {
    background: var(--ink);
    color: var(--paper);
  }

  .scroll {
    flex: 1;
    min-height: 0;
    overflow: auto;
    user-select: text;
  }
</style>
