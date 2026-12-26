<!-- What needs a look on many pages of one site, opened one after the other. -->
<script lang="ts">
  import { Clipboard } from '@wailsio/runtime'
  import { Service as Panes, type Pane } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
  import Bench, { type Tabs } from './Bench.svelte'
  import { howItEnded, pathOf, siteAsMarkdown, siteFaults, whyNot } from './site'
  import { walk } from './walk.svelte'

  interface Props {
    panes: Pane[]
    /** The page that is open, and that the walk begins at. */
    address: string
    tabs: Tabs
    /** Opens a page in the panes, and shows what Check finds on it. */
    open: (address: string) => void
    say: (words: string) => void
    /** Runs something, and says what went wrong if it did. */
    attempt: (work: Promise<unknown>) => void
    close: () => void
  }

  const { panes, address, tabs, open, say, attempt, close }: Props = $props()

  const WAYS = [
    { by: 'links', name: 'Follow links' },
    { by: 'sitemap', name: 'Its sitemap' },
    { by: 'list', name: 'A list' },
  ]

  async function go() {
    Object.assign(walk, { going: true, from: address, walked: [], end: undefined, widths: Object.fromEntries(panes.map(({ id, width }) => [id, width])) })
    try {
      await Panes.WalkSite({ from: address, by: walk.by, list: walk.list.split('\n'), most: walk.most })
    } finally {
      walk.going = false
    }
  }

  const looked = $derived(walk.walked.filter(({ problem }) => !problem))
  const not = $derived(walk.walked.filter(({ problem }) => problem))
  const found = $derived(siteFaults(walk.walked, (pane) => walk.widths[pane] ?? 0))
  const known = $derived(walk.walked.at(-1)?.known ?? 0)
  const report = () => siteAsMarkdown(found, walk.walked, walk.from)
  async function copy() {
    await Clipboard.SetText(report())
    say('Copied what the whole site needs, as Markdown.')
  }
  async function save() {
    if (await Panes.SaveReport(walk.from, report())) say('Saved the report.')
  }
</script>

<Bench title="Many pages" about="What needs a look on a whole site" {tabs} {close}>
  {#snippet controls()}
    {#if walk.walked.length > 0 && !walk.going}
      <button onclick={() => attempt(copy())}>Copy all</button>
      <button onclick={() => attempt(save())}>Save a report</button>
    {/if}
    {#if walk.going}
      <button class="main" onclick={() => attempt(Panes.StopWalk())}>Stop</button>
    {:else}
      <button class="main" disabled={!/^https?:/.test(address)} onclick={() => attempt(go())}>Look at them</button>
    {/if}
  {/snippet}
  <div class="sides">
    <section aria-label="Which pages">
      <h3>Which pages</h3>
      <div class="ways" role="group" aria-label="Which pages">
        {#each WAYS as { by, name } (by)}<button aria-pressed={walk.by === by} disabled={walk.going} onclick={() => (walk.by = by)}>{name}</button>{/each}
      </div>
      {#if walk.by === 'list'}
        <label>An address on each line <textarea rows="5" spellcheck="false" placeholder="/about" disabled={walk.going} bind:value={walk.list}></textarea></label>
      {/if}
      <label class="most">At most <input type="number" min="1" max="200" disabled={walk.going} bind:value={walk.most} /> pages</label>
      <p class="quiet">
        Every pane opens them one after the other, with a second's rest between them, and then goes back. It only goes to addresses: it never sends a form, and passes by links that would sign you out or delete something.
      </p>
    </section>
    <div class="all">
      <p role="status">
        {#if walk.going}
          {walk.walked.length === 0 ? 'Opening the first page.' : `Looked at ${walk.walked.length} of ${known === walk.most ? `at most ${known}` : `the ${known} known so far`}. The last was ${pathOf(walk.walked.at(-1)?.address ?? '')}.`}
        {:else if walk.end}
          {howItEnded(walk.end, walk.walked.length).join(' ')}
        {:else if !/^https?:/.test(address)}
          Open a page of the site first.
        {:else}
          Nothing has been looked at yet.
        {/if}
      </p>
      {#if looked.length > 0 && found.length === 0}<p>Nothing was found{walk.going ? ' so far' : ''}. That doesn't mean that nothing is wrong.</p>{/if}
      {#if found.length > 0}
        <ol aria-label="What needs a look on the site">
          {#each found as fault (fault.key)}
            <li>
              <p><b>{fault.bad ? 'Wrong' : 'Worth a look'}</b> {fault.about} <code>{fault.name}</code></p>
              <details>
                <summary>{fault.pages.length === 1 ? '1 page' : `${fault.pages.length} pages`}</summary>
                <ul>
                  {#each fault.pages as page (page.address)}
                    <li><button disabled={walk.going} title="Open it in the panes" onclick={() => open(page.address)}>{pathOf(page.address)}</button> <small>at {page.widths.join(', ')}</small></li>
                  {/each}
                </ul>
              </details>
            </li>
          {/each}
        </ol>
      {/if}
      {#if not.length > 0}
        <h3>Pages that weren't looked at</h3>
        <ul>
          {#each not as page (page.address)}<li><code>{pathOf(page.address)}</code> {whyNot(page)}</li>{/each}
        </ul>
      {/if}
    </div>
  </div>
</Bench>

<style>
  .sides {
    display: grid;
    flex: 1;
    grid-template-columns: minmax(220px, 320px) minmax(0, 1fr);
    min-height: 0;
    background: var(--paper);
  }

  section,
  .all {
    padding: 12px 20px;
    overflow: auto;
  }

  section {
    border-inline-end: 1px solid var(--line);
  }

  h3,
  p {
    margin: 0 0 8px;
  }

  .ways {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
    margin-block-end: 12px;
  }

  .ways button[aria-pressed='true'] {
    border-color: var(--ink);
    background: var(--ink);
    color: var(--paper);
  }

  label {
    display: block;
    margin-block-end: 12px;
    font-weight: 500;
  }

  textarea {
    display: block;
    width: 100%;
    margin-block-start: 4px;
    font: 400 12px/20px var(--code);
    resize: vertical;
  }

  .most input {
    width: 76px;
  }

  .quiet,
  small {
    color: var(--quiet);
    font-size: var(--small);
    line-height: 20px;
  }

  ol,
  ul {
    margin: 0 0 12px;
    padding: 0;
    list-style: none;
  }

  ol > li {
    padding-block: 8px;
    border-block-end: 1px solid var(--line);
  }

  ol p {
    margin: 0;
  }

  summary {
    padding-block: 4px;
    cursor: pointer;
  }

  li button {
    height: auto;
    padding: 2px 6px;
    border-color: transparent;
    background: none;
    font: 400 12px/20px var(--code);
    text-align: start;
    white-space: normal;
    overflow-wrap: anywhere;
  }

  li button:enabled:hover {
    background: var(--deep);
  }

  code {
    font: 400 12px/20px var(--code);
    overflow-wrap: anywhere;
  }

  @container bench (max-width: 760px) {
    .sides {
      grid-template-columns: minmax(0, 1fr);
      overflow: auto;
    }

    section {
      border-block-end: 1px solid var(--line);
      border-inline-end: 0;
    }

    section,
    .all {
      overflow: visible;
    }
  }
</style>
