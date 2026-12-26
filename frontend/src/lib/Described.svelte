<!-- What a page says about itself to search engines, and to a system that installs it. -->
<script lang="ts">
  import type { Described } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
  import AsApp from './AsApp.svelte'
  import { iconNote, keptBy, manifestRows, pieces, startOf } from './structured'

  interface Props {
    described?: Described
    /** The page's own title. */
    title: string
    visit: (address: string) => void
  }

  const { described, title, visit }: Props = $props()

  const things = $derived(pieces(described?.blocks ?? []))
  const manifest = $derived(described?.manifest)
</script>

<div class="sides">
  <!-- svelte-ignore a11y_no_noninteractive_tabindex -->
  <section aria-label="Structured data" tabindex="0">
    <h3>Structured data</h3>
    {#if !described}
      <p>Looking.</p>
    {:else if !things.length}
      <p>There is none on this page. Search results show it as an ordinary link.</p>
    {:else}
      <ul>
        {#each things as { from, type, name, as, problem, needs, better, text }, i (i)}
          <li>
            <strong>{type || 'Unknown'}</strong>
            {#if name}<span class="name">{name}</span>{/if}
            <small>{from}</small>
            {#if problem}
              <p class="wrong">{problem}</p>
            {:else if !as}
              <p>Google doesn't say that it shows this kind in a form of its own.</p>
            {:else if needs.length}
              <p class="wrong">Can't be shown as {as} without <code>{needs.join(', ')}</code></p>
            {:else}
              <p>Has what it needs to be shown as {as}.</p>
            {/if}
            {#if better.length}<p>Better with <code>{better.join(', ')}</code></p>{/if}
            <details><summary>What is written</summary><pre>{text}</pre></details>
          </li>
        {/each}
      </ul>
    {/if}
  </section>
  <!-- svelte-ignore a11y_no_noninteractive_tabindex -->
  <section aria-label="Manifest" tabindex="0">
    <h3>Manifest</h3>
    {#if !manifest}
      <p>Looking.</p>
    {:else if !manifest.address}
      <p>The page names no manifest, so it can't be installed as an app of its own.</p>
      {#if manifest.touch.address}<AsApp {manifest} {title} />{/if}
    {:else}
      <p class="at">{manifest.address}</p>
      {#if manifest.problem}
        <p class="wrong">{manifest.problem === 'status' ? "It can't be fetched." : "It isn't JSON that can be read."}</p>
      {/if}
      {#each manifest.faults as fault, i (i)}<p class="wrong">{fault}</p>{/each}
      {#if !manifest.problem}
        {@const kept = keptBy(manifest.kept)}
        {@const start = startOf(manifest)}
        {#if kept.length}
          <p>What keeps this browser from installing it:</p>
          <ul class="kept">{#each kept as by (by)}<li class="wrong">{by}</li>{/each}</ul>
        {:else}
          <p>This browser would offer to install it.</p>
        {/if}
        <AsApp {manifest} {title} />
        {#if start}<button onclick={() => visit(start)}>Open where it starts</button>{/if}
        <table>
          <tbody>
            {#each manifestRows(manifest) as { tag, value, note, wrong } (tag)}
              <tr>
                <th scope="row">{tag}</th>
                <td>
                  {#if value}<code>{value}</code>{:else}<span class="quiet">Not there</span>{/if}
                  {#if note}<span class="note" class:wrong>{note}</span>{/if}
                </td>
              </tr>
            {/each}
            {#each manifest.icons as icon, i (i)}
              {@const { note, wrong } = iconNote(icon)}
              <tr>
                <th scope="row">{icon.sizes || 'icon'}</th>
                <td><code>{icon.address}</code><span class="note" class:wrong>{note}{icon.purpose ? `, ${icon.purpose}` : ''}</span></td>
              </tr>
            {/each}
          </tbody>
        </table>
      {/if}
    {/if}
  </section>
</div>

<style>
  .sides {
    display: grid;
    flex: 1;
    grid-template-columns: minmax(0, 1fr) minmax(300px, 440px);
    min-height: 0;
    background: var(--paper);
    user-select: text;
  }

  section {
    padding: 12px 20px;
    overflow: auto;
  }

  section + section {
    border-inline-start: 1px solid var(--line);
  }

  section:focus-visible {
    outline-offset: -2px;
  }

  h3 {
    margin: 0 0 4px;
    font: 500 var(--small)/20px var(--reading);
  }

  p {
    margin: 2px 0;
  }

  ul {
    margin: 0;
    padding: 0;
    list-style: none;
  }

  li {
    padding-block: 8px;
    border-block-end: 1px solid var(--line);
  }

  .kept {
    margin-block-end: 8px;
  }

  .kept li {
    padding-block: 2px;
    border: 0;
  }

  .name {
    margin-inline-start: 8px;
    overflow-wrap: anywhere;
  }

  small,
  .quiet,
  .note,
  summary {
    color: var(--quiet);
  }

  small {
    margin-inline-start: 8px;
    font: 400 12px/16px var(--code);
  }

  code,
  pre,
  .at {
    overflow-wrap: anywhere;
    font: 400 12px/20px var(--code);
  }

  pre {
    margin: 4px 0;
    padding: 8px 12px;
    background: var(--warm);
    white-space: pre-wrap;
  }

  .wrong {
    color: var(--wrong);
    font-weight: 500;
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

  th {
    width: 132px;
    font: 400 12px/20px var(--code);
  }

  .note {
    display: block;
  }

  .note.wrong {
    color: var(--wrong);
  }

  @container bench (max-width: 760px) {
    .sides {
      display: block;
      overflow: auto;
    }

    section + section {
      border-block-start: 1px solid var(--line);
      border-inline-start: 0;
    }
  }
</style>
