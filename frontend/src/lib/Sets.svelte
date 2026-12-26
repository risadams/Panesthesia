<!-- Panes that were saved under a name, to be had again. -->
<script lang="ts">
  import { untrack } from 'svelte'
  import { Service as Panes, type Set as Saved } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
  import Icon from './Icon.svelte'
  import { reason } from './reason'

  interface Props {
    /** Every set there is. */
    sets: Saved[]
    changed: (sets: Saved[]) => void
    /** The one that was used or saved last, which its name is offered for. */
    last: string
    /** How the panes lie: "row", "free", or nothing if they are wrapped. */
    layout: string
    /** Where the page that is open is, if one is. */
    at: string
    /** How many panes there are. */
    count: number
    use: (name: string) => void
    /** Saves one to a file. */
    pass: (name: string) => Promise<void>
    /** Adds those of a file. */
    bring: () => Promise<void>
    saved: (name: string) => void
    close: () => void
  }

  const { sets, changed, last, layout, at, count, use, pass, bring, saved, close }: Props = $props()

  let menu: HTMLElement
  let name = $state(untrack(() => last))
  let page = $state(untrack(() => sets.find((set) => set.name === last)?.address !== ''))
  let renaming = $state('')
  let renamed = $state('')
  let problem = $state('')

  const same = (one: string, other: string) => one.trim().toLowerCase() === other.trim().toLowerCase()
  const known = $derived(sets.find((set) => same(set.name, name)))
  const hostOf = (address: string) => (URL.canParse(address) ? new URL(address).host : '')
  const about = ({ panes, address }: Saved) => `${(panes ?? []).map(({ width }) => width).join(', ')}${address ? ` at ${hostOf(address)}` : ''}`

  async function change(work: Promise<Saved[] | null>) {
    problem = ''
    try {
      changed((await work) ?? [])
      return true
    } catch (error) {
      problem = reason(error)
      return false
    }
  }

  function files(work: Promise<void>) {
    problem = ''
    work.catch((error: unknown) => (problem = reason(error)))
  }

  async function save(event: SubmitEvent) {
    event.preventDefault()
    if (await change(Panes.SaveSet(name, layout, page && at !== ''))) saved(name)
  }

  async function rename(event: SubmitEvent) {
    event.preventDefault()
    if (await change(Panes.RenameSet(renaming, renamed))) renaming = ''
  }

  function leave(event: Event) {
    // The button that opens it closes it as well.
    if (event.target instanceof Element && !menu.contains(event.target) && !event.target.closest('[aria-expanded]')) close()
  }

  // The keys go here once it is open, and back to the button when it closes.
  function take(element: HTMLElement) {
    const before = document.activeElement
    element.querySelector<HTMLElement>('button, input')?.focus()
    return () => {
      if (before instanceof HTMLElement && (document.activeElement === document.body || element.contains(document.activeElement))) before.focus()
    }
  }

  const focused = (element: HTMLInputElement) => element.select()
</script>

<svelte:window onpointerdown={leave} onkeydown={(event) => event.key === 'Escape' && (renaming ? (renaming = '') : close())} />

<div class="menu" role="dialog" aria-label="Sets of panes" bind:this={menu} {@attach take}>
  <h3>Saved sets</h3>
  {#if sets.length === 0}
    <p>None yet. A set is the panes as they are now, under a name.</p>
  {:else}
    <ul>
      {#each sets as set (set.name)}
        <li>
          {#if renaming === set.name}
            <form onsubmit={rename}>
              <input aria-label="New name for {set.name}" maxlength="60" required bind:value={renamed} {@attach focused} />
              <button>Rename</button>
            </form>
          {:else}
            <button class="use" title={about(set)} onclick={() => use(set.name)}><strong>{set.name}</strong> <span>{about(set)}</span></button>
            <button
              class="icon small"
              aria-label="Rename {set.name}"
              title="Rename"
              onclick={() => {
                renamed = set.name
                renaming = set.name
              }}><Icon name="build" size={14} /></button
            >
            <button class="icon small" aria-label="Save {set.name} to a file" title="Save to a file" onclick={() => files(pass(set.name))}><Icon name="file" size={14} /></button>
            <button class="icon small" aria-label="Remove {set.name}" title="Remove" onclick={() => void change(Panes.RemoveSet(set.name))}><Icon name="close" size={14} /></button>
          {/if}
        </li>
      {/each}
    </ul>
  {/if}
  <form class="save" onsubmit={save}>
    <label>
      <span>Save {count === 1 ? 'the pane' : `these ${count} panes`} as</span>
      <input maxlength="60" required autocomplete="off" disabled={count === 0} bind:value={name} />
    </label>
    <button disabled={count === 0}>{known ? 'Replace' : 'Save'}</button>
    {#if at}<label class="page"><input type="checkbox" bind:checked={page} /> Open {hostOf(at)} with them</label>{/if}
  </form>
  <p class="files"><button onclick={() => files(bring())}>Open a file</button> <span>Adds the sets that someone saved to it.</span></p>
  {#if problem}<p class="wrong" role="alert">{problem}</p>{/if}
</div>

<style>
  .menu {
    position: absolute;
    z-index: 6;
    inset-block-start: var(--bar, 48px);
    inset-inline-start: 12px;
    box-sizing: border-box;
    width: min(440px, calc(100% - 24px));
    max-height: calc(100% - var(--bar, 48px) - 12px);
    padding: 16px;
    overflow: auto;
    border: var(--stroke) solid var(--edge);
    border-radius: var(--corner-large);
    background: var(--paper);
  }

  h3,
  p {
    margin: 0 0 8px;
  }

  ul {
    margin: 0;
    padding: 0;
    list-style: none;
  }

  li {
    display: flex;
    gap: 4px;
    align-items: center;
  }

  .use {
    display: flex;
    flex: 1;
    gap: 12px;
    justify-content: space-between;
    align-items: baseline;
    min-width: 0;
    border-color: transparent;
    background: none;
    text-align: start;
  }

  .use:hover {
    background: var(--deep);
  }

  strong {
    flex: none;
    max-width: 60%;
    overflow: hidden;
    font-weight: 500;
    text-overflow: ellipsis;
  }

  .use span {
    overflow: hidden;
    color: var(--quiet);
    font: 400 12px/20px var(--code);
    text-overflow: ellipsis;
  }

  form {
    display: flex;
    flex: 1;
    flex-wrap: wrap;
    gap: 8px;
    align-items: end;
  }

  li form {
    align-items: center;
    padding-block: 2px;
  }

  form input:not([type='checkbox']) {
    flex: 1;
    min-width: 0;
  }

  .save {
    margin-block-start: 12px;
    padding-block-start: 12px;
    border-block-start: 1px solid var(--line);
  }

  .save label:not(.page) {
    display: grid;
    flex: 1;
    gap: 4px;
  }

  .page {
    display: flex;
    flex-basis: 100%;
    gap: 8px;
    align-items: center;
  }

  .files {
    display: flex;
    gap: 12px;
    align-items: center;
    margin: 12px 0 0;
    padding-block-start: 12px;
    border-block-start: 1px solid var(--line);
  }

  .files button {
    flex: none;
  }

  .wrong {
    margin: 8px 0 0;
    color: var(--wrong);
    font-weight: 500;
  }
</style>
