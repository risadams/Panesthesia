<!-- How a link to the page looks where it is shared, and what the page says for that. -->
<script module lang="ts">
  const PARTS = {
    link: { name: 'Link', about: 'How a link to this page looks, as far as is known. Each place decides for itself' },
    data: { name: 'Search and install', about: 'What search engines read, and what installs the site as an app' },
    pictures: { name: 'Pictures', about: 'To show somebody what you see' },
  }
  export type Part = keyof typeof PARTS
</script>

<script lang="ts">
  import { Clipboard } from '@wailsio/runtime'
  import { untrack } from 'svelte'
  import { Service as Panes, type Described as Told, type Found, type Head, type Pane } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
  import Bench, { type Tabs } from './Bench.svelte'
  import Described from './Described.svelte'
  import { newestOnly } from './input'
  import Pictures from './Pictures.svelte'
  import { own, PLACES, ROOM, rows, toAdd, wordsIn } from './share'
  import { isDark } from './theme.svelte'

  interface Props {
    /** The pane whose page it is, if there is one. */
    pane?: Pane
    /** Which part of it shows. */
    part: Part
    turn: (part: Part) => void
    /** What is picked, if it shows in that pane. */
    element?: string
    /** Whether the next press in a pane picks. */
    aiming: boolean
    aim: (on: boolean) => void
    /** Copies what is in sight, or the picked element, or opens it to be drawn on. */
    copy: (element: boolean) => void
    mark: (element: boolean) => void
    recording: boolean
    record: (id?: number) => void
    /** Where that is. */
    at: string
    loading: boolean
    /** Whether pictures are being taken. */
    picturing: boolean
    /** Saves a picture of a pane's whole page, or of every pane's. */
    picture: (id?: number) => void
    /** Opens an address in every pane. */
    visit: (address: string) => void
    attempt: (work: Promise<unknown>) => void
    close: () => void
  }

  const { pane, part, turn, element, aiming, aim, copy: copyShot, mark, recording, record, at, loading, picturing, picture, visit, attempt, close }: Props = $props()

  const tabs = $derived<Tabs>({ tool: 'Share', label: 'Share shows', names: Object.values(PARTS).map(({ name }) => name), on: PARTS[part].name, turn: (to) => turn((Object.keys(PARTS) as Part[]).find((one) => PARTS[one].name === to) ?? 'link') })

  const id = $derived(pane?.id)
  // With less room than this, what is written and what comes of it are under each other, and the tags last.
  const NARROW = 760
  let width = $state(0)
  let head = $state.raw<Head>()
  let found = $state.raw<Found>()
  // What was typed in place of the page's own words, until another page comes.
  let title = $state<string>()
  let description = $state<string>()

  const words = $derived(head && own(head))
  const shown = $derived({ title: title ?? words?.title ?? '', description: description ?? words?.description ?? '' })
  const site = $derived(head ? new URL(head.address).host.replace(/^www\./, '') : '')
  const tags = $derived(head ? toAdd(head, shown) : '')

  const look = newestOnly(async (of: number | undefined) => {
    const got = of ? await Panes.Head(of).catch(() => undefined) : undefined // It has no page open.
    if (of === id && JSON.stringify(got) !== JSON.stringify(head)) head = got
  })
  // The picture is fetched again only once the page names another, or is loaded again.
  const behind = newestOnly(async ({ of, picture }: { of: number; picture: string }) => {
    const got = await Panes.Behind(of).catch(() => undefined)
    if (of === id && head?.picture === picture) found = got
  })

  $effect(() => {
    void at
    title = description = undefined
  })
  $effect(() => {
    const of = id
    void [at, loading]
    untrack(() => look(of))
    // A page can write its tags with a script, at any time.
    const again = setInterval(() => look(of), 2000)
    return () => clearInterval(again)
  })
  const named = $derived(head?.picture)
  const address = $derived(head?.address)
  $effect(() => {
    if (!id || named === undefined || !address || loading) return
    found = undefined
    behind({ of: id, picture: named })
  })

  let described = $state.raw<Told>()
  const describe = newestOnly(async (of: number) => {
    const got = await Panes.Described(of).catch(() => undefined)
    if (of === id) described = got
  })
  const rest = $derived(head?.rest)
  $effect(() => {
    if (part !== 'data' || !id || rest === undefined || !address || loading) return
    described = undefined
    describe(id)
  })

  const drawn = $derived(found?.picture.number ? `/frames?card=${found.picture.number}` : '')
  let night = $state(isDark())

  let copied = $state('')
  async function copy() {
    await Clipboard.SetText(tags)
    copied = tags
  }

  const room = (text: string, most: number) => `${text.length} of about ${most}`
</script>

{#snippet previews()}
  <div class="group" role="group" aria-label="Previews">
    <button aria-pressed={!night} onclick={() => (night = false)}>Light</button>
    <button aria-pressed={night} onclick={() => (night = true)}>Dark</button>
  </div>
{/snippet}

{#snippet tagged(head: Head)}
  <table>
    <thead><tr><th scope="col">Tag</th><th scope="col">On the page</th></tr></thead>
    <tbody>
      {#each rows(head, found) as { tag, value, note, wrong } (tag)}
        <tr>
          <th scope="row">{tag}</th>
          <td>
            {#if value}<span class="value" title={value}>{value}</span>{:else if tag !== 'robots'}<span class="missing">Not there</span>{/if}
            {#if note}<span class="note" class:wrong>{note}</span>{/if}
          </td>
        </tr>
      {/each}
    </tbody>
  </table>
{/snippet}

<Bench title="Share" about={PARTS[part].about} {tabs} controls={part === 'link' ? previews : undefined} {close}>
  {#if !head}
    <p class="empty">{loading ? 'The page is loading.' : 'No page is open in this pane.'}</p>
  {:else if part === 'data'}
    <Described {described} title={head.title} {visit} />
  {:else if part === 'pictures' && pane}
    <Pictures {pane} {element} {aiming} {aim} {picturing} {picture} copy={copyShot} {mark} {recording} {record} />
  {:else}
    <div class="sides" class:narrow={width <= NARROW} bind:clientWidth={width}>
      <section class="page" aria-label="What the page says">
        <label>
          <span>Title <small class:over={shown.title.length > ROOM.title}>{room(shown.title, ROOM.title)}</small></span>
          <input data-stop value={shown.title} oninput={({ currentTarget }) => (title = currentTarget.value)} autocomplete="off" />
        </label>
        <label>
          <span>Description <small class:over={shown.description.length > ROOM.description}>{room(shown.description, ROOM.description)}</small></span>
          <textarea rows="3" value={shown.description} oninput={({ currentTarget }) => (description = currentTarget.value)}></textarea>
        </label>
        <div class="add">
          <button class="main" disabled={!tags} onclick={() => attempt(copy())}>{tags && copied === tags ? 'Copied' : 'Copy the tags to add'}</button>
          {#if title !== undefined || description !== undefined}
            <button onclick={() => (title = description = undefined)}>Undo</button>
          {:else if !tags}
            <span>There are none to add.</span>
          {/if}
        </div>
        {#if width > NARROW}{@render tagged(head)}{/if}
      </section>
      <!-- svelte-ignore a11y_no_noninteractive_tabindex -->
      <div class="wall" class:night tabindex="0" role="region" aria-label="Previews of a link">
        {#each PLACES as place (place.name)}
          {@const theirs = wordsIn(place, head)}
          {@const [name, about] = [title ?? theirs.title, description ?? theirs.description]}
          <article aria-label={place.name}>
            <h3>{place.name}</h3>
            <div class="card {place.picture}">
              {#if place.picture !== 'none' && drawn}<img src={drawn} alt="" />{/if}
              <div class="words">
                {#if place.siteFirst}<small>{site}</small>{/if}
                {#if place.title}<strong>{name || site}</strong>{/if}
                {#if place.description && about}<p>{about}</p>{/if}
                {#if !place.siteFirst}<small>{site}</small>{/if}
              </div>
            </div>
          </article>
        {/each}
      </div>
      {#if width <= NARROW}<section class="page" aria-label="The tags">{@render tagged(head)}</section>{/if}
    </div>
  {/if}
</Bench>

<style>
  .empty {
    flex: 1;
    padding: 8px 20px;
    background: var(--paper);
  }

  .sides {
    display: grid;
    flex: 1;
    grid-template-columns: minmax(300px, 400px) minmax(0, 1fr);
    min-height: 0;
  }

  .page {
    padding: 12px 20px;
    overflow: auto;
    border-inline-end: 1px solid var(--line);
    background: var(--paper);
    user-select: text;
  }

  label {
    display: block;
    margin-block-end: 12px;
  }

  label span {
    display: flex;
    justify-content: space-between;
    align-items: baseline;
    margin-block-end: 4px;
    font-weight: 500;
  }

  small {
    color: var(--quiet);
    font: 400 12px/16px var(--code);
  }

  .over {
    color: var(--waiting);
  }

  input {
    width: 100%;
  }

  textarea {
    box-sizing: border-box;
    width: 100%;
    padding: 6px 10px;
    border: 1px solid var(--edge);
    border-radius: var(--corner);
    background: var(--paper);
    color: inherit;
    font: inherit;
    resize: vertical;
  }

  .add {
    display: flex;
    gap: 12px;
    align-items: center;
    margin-block-end: 12px;
  }

  .add span {
    color: var(--quiet);
  }

  table {
    width: 100%;
    border-spacing: 0;
    table-layout: fixed;
    font-size: var(--small);
    line-height: 20px;
  }

  th,
  td {
    padding: 4px 8px 4px 0;
    border-block-end: 1px solid var(--line);
    text-align: start;
    vertical-align: top;
  }

  thead th {
    color: var(--quiet);
    font-weight: 500;
  }

  th:first-child {
    width: 124px;
  }

  tbody th,
  .value {
    font: 400 12px/20px var(--code);
  }

  .value,
  .note {
    display: block;
    overflow-wrap: anywhere;
  }

  .value {
    display: -webkit-box;
    overflow: hidden;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 3;
    line-clamp: 3;
  }

  .missing,
  .note {
    color: var(--quiet);
  }

  .note.wrong {
    color: var(--wrong);
    font-weight: 500;
  }

  /* These aren't the app's: they are how other places look, in plain greys of their own. */
  .wall {
    --back: #f2f2f2;
    --card: #fff;
    --edges: #d0d0d0;
    --words: #1b1b1b;
    --lesser: #5c5c5c;
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(240px, 1fr));
    gap: 20px;
    align-content: start;
    padding: 16px 20px;
    overflow: auto;
    background: var(--back);
    color: var(--words);
    font-family: system-ui, sans-serif;
  }

  .wall.night {
    --back: #17181a;
    --card: #242629;
    --edges: #45484d;
    --words: #ececec;
    --lesser: #b0b3b8;
  }

  .wall:focus-visible {
    outline-offset: -2px;
  }

  h3 {
    margin: 0 0 6px;
    color: var(--lesser);
    font: 500 var(--small)/20px var(--reading);
  }

  .card {
    display: flex;
    flex-direction: column;
    overflow: hidden;
    border: 1px solid var(--edges);
    border-radius: 8px;
    background: var(--card);
  }

  .below {
    flex-direction: column-reverse;
  }

  .beside {
    flex-direction: row;
  }

  .card img {
    display: block;
    width: 100%;
    aspect-ratio: 1.91;
    object-fit: cover;
  }

  .beside img {
    flex: none;
    width: 88px;
    aspect-ratio: 1;
  }

  .words {
    min-width: 0;
    padding: 10px 12px;
  }

  .words small {
    display: block;
    overflow: hidden;
    color: var(--lesser);
    font: 400 12px/16px system-ui, sans-serif;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .words strong,
  .words p {
    display: -webkit-box;
    margin: 2px 0;
    overflow: hidden;
    overflow-wrap: anywhere;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 2;
    line-clamp: 2;
  }

  .words strong {
    font: 600 15px/20px system-ui, sans-serif;
  }

  .words p {
    color: var(--lesser);
    font: 400 13px/18px system-ui, sans-serif;
  }

  .sides.narrow {
    display: block;
    overflow: auto;
  }

  .narrow .page {
    border-block-end: 1px solid var(--line);
    border-inline-end: 0;
  }
</style>
