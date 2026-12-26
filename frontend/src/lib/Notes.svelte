<script lang="ts">
  import { Events } from '@wailsio/runtime'
  import { Service as Panes, type LeftNote } from '../../bindings/github.com/risadams/panesthesia/internal/panes'

  interface Props {
    /** The pane where something is picked, if anything is. */
    pane?: number
    /** What it is called. */
    name: string
    /** The address of the page that is open. */
    at: string
    /** Picks what a note is about, in every pane. */
    show: (note: number) => Promise<unknown>
    /** Opens an address in the panes. */
    visit: (address: string) => void
    /** Does something, and says so if it fails. */
    attempt: (work: Promise<unknown>) => void
  }

  const { pane, name, at, show, visit, attempt }: Props = $props()

  let notes = $state.raw<LeftNote[]>([])
  $effect(() => {
    let told = false
    const stop = Events.On('noted', ({ data }) => {
      told = true
      notes = data ?? []
    })
    attempt(Panes.Notes().then((all) => void (told || (notes = all ?? []))))
    return stop
  })

  const page = $derived(URL.canParse(at) ? new URL(at).origin + new URL(at).pathname : '')
  const here = $derived(notes.filter(({ site, path }) => site + path === page))
  const elsewhere = $derived(notes.filter(({ site, path }) => site + path !== page))

  let draft = $state('')
  const more = $state<Record<number, string>>({})
  async function leave() {
    if (!pane) return
    await Panes.LeaveNote(pane, draft)
    draft = ''
  }
  async function add(id: number) {
    await Panes.AddToNote(id, more[id] ?? '')
    delete more[id]
  }
  const submits = (work: () => Promise<unknown>) => (event: SubmitEvent) => {
    event.preventDefault()
    attempt(work())
  }
</script>

{#snippet written({ id, said, done }: LeftNote)}
  {#each said ?? [] as { by, text }, i (i)}
    <p class:answer={by}>{#if by}<strong>{by}</strong>{/if}{text}</p>
  {/each}
  {#if done}<p class="done">The agent says that it's done.</p>{/if}
  <button aria-label="Remove note {id}" onclick={() => attempt(Panes.RemoveNote(id))}>Remove</button>
{/snippet}

<section aria-label="Notes">
  <h3>Notes</h3>
  {#if pane}
    <form onsubmit={submits(leave)}>
      <label>On {name}<textarea rows="2" bind:value={draft}></textarea></label>
      <button disabled={!draft.trim()}>Leave the note</button>
    </form>
  {:else if notes.length === 0}
    <p>Pick an element to leave a note on it. An agent that you let connect can read it and answer.</p>
  {/if}
  {#each here as note (note.id)}
    <article aria-label="Note {note.id}">
      <button class="about" title={note.in?.join(' › ')} aria-label="Pick {note.name}, which note {note.id} is on" onclick={() => attempt(show(note.id))}>{note.name}</button>
      {@render written(note)}
      <form class="more" onsubmit={submits(() => add(note.id))}>
        <input type="text" aria-label="Add to note {note.id}" placeholder="Add to it" autocomplete="off" bind:value={() => more[note.id] ?? '', (text) => (more[note.id] = text)} />
        <button aria-label="Add this to note {note.id}" disabled={!more[note.id]?.trim()}>Add</button>
      </form>
    </article>
  {/each}
  {#if elsewhere.length > 0}
    <details>
      <summary>On other pages <span>{elsewhere.length}</span></summary>
      {#each elsewhere as note (note.id)}
        <article aria-label="Note {note.id}">
          <button class="about" title={note.site + note.path} aria-label="Open {note.path}, which note {note.id} is on" onclick={() => visit(note.site + note.path)}>{note.path}</button>
          {@render written(note)}
        </article>
      {/each}
    </details>
  {/if}
</section>

<style>
  section {
    padding: 12px 16px;
    border-block-end: 1px solid var(--line);
  }

  h3 {
    margin-block-end: 6px;
  }

  form {
    display: grid;
    gap: 8px;
    justify-items: start;
  }

  label {
    display: grid;
    gap: 2px;
    width: 100%;
    font-size: var(--small);
    overflow-wrap: anywhere;
  }

  textarea {
    width: 100%;
    font: inherit;
    resize: vertical;
  }

  article {
    margin-block-start: 10px;
    padding: 8px 10px;
    border: var(--stroke) solid var(--edge);
    border-radius: var(--corner);
    background: var(--paper);
  }

  article p {
    margin: 6px 0;
    font-size: var(--small);
    white-space: pre-wrap;
    overflow-wrap: anywhere;
  }

  .answer {
    padding-inline-start: 10px;
    border-inline-start: 2px solid var(--edge);
  }

  .answer strong {
    display: block;
  }

  .done {
    font-weight: 500;
  }

  .about {
    display: block;
    max-width: 100%;
    overflow: hidden;
    font: 400 12px/20px var(--code);
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .more {
    grid-template-columns: 1fr auto;
    margin-block-start: 8px;
  }

  .more input {
    width: 100%;
    min-width: 0;
    height: 30px;
    padding: 0 8px;
  }

  summary {
    margin-block-start: 10px;
    font-weight: 500;
  }

  summary span {
    color: var(--quiet);
    font: 400 12px/20px var(--code);
  }
</style>
