<!-- What was changed in the panes, which can be undone or taken along as CSS. -->
<script lang="ts">
  import { Clipboard } from '@wailsio/runtime'
  import { Service as Panes, type Changed, type Pane } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
  import { countOf, cssOf } from './inspect'

  interface Props {
    /** Those that are awake. */
    panes: Pane[]
    changes: Changed[]
    /** Does something, and says so if it fails. */
    attempt: (work: Promise<unknown>) => void
  }

  const { panes, changes, attempt }: Props = $props()

  const css = $derived(cssOf(changes))
  let copied = $state('')
  async function copy() {
    await Clipboard.SetText(css)
    copied = css
  }
  const without = (missing: number[]) => (missing.length === panes.length ? "This page doesn't have it" : `Not in ${missing.map((id) => panes.find((pane) => pane.id === id)?.width).join(', ')}`)
</script>

<section>
  {#if changes.length > 0}
    <h3>{countOf(changes)}</h3>
    <p>In the panes only, until you undo it. No file is changed.</p>
    {#each changes as { id, kind, file, line, selector, missing, to, around } (id)}
      <div class="change">
        <code title={kind === 'words' ? `The words of ${selector}` : kind === 'own' ? [...(around ?? []), 'A rule of yours'].join(', ') : `${file}${line ? `:${line}` : ''}`}>{kind === 'words' ? `“${to}”` : selector}</code>
        {#if missing?.length}<span class="wrong">{without(missing)}</span>{/if}
        <button aria-label="Undo the change to {selector}" onclick={() => attempt(Panes.Revert(id))}>Undo</button>
      </div>
    {/each}
    <div class="all">
      <button class="main" onclick={() => attempt(copy())}>{copied === css ? 'Copied' : 'Copy the CSS'}</button>
      {#if changes.length > 1}<button onclick={() => attempt(Panes.Revert(0))}>Undo all</button>{/if}
    </div>
  {:else}
    <p>Nothing yet. What you change in an element's CSS or words is listed here, and no file is changed.</p>
  {/if}
</section>

<style>
  section {
    padding: 12px 20px;
  }

  h3 {
    margin-block-end: 6px;
  }

  .change,
  .all {
    display: flex;
    gap: 8px;
    align-items: center;
    margin-block-start: 6px;
  }

  .all {
    margin-block-start: 14px;
  }

  .change code {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    font-size: 12px;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .wrong {
    color: var(--wrong);
    font-size: var(--small);
  }
</style>
