<!-- What console.table was given, with what each pane has in every cell. -->
<script lang="ts">
  import type { Pane } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
  import { sorted, tableOf, type One } from './values'
  import Worth from './Worth.svelte'

  const { ones, panes }: { ones: One[]; panes: Pane[] } = $props()

  const table = $derived(tableOf(ones))
  // The names of the rows are before the first column.
  let by = $state<number>()
  let down = $state(false)
  const rows = $derived(by === undefined || by >= table.columns.length ? table.rows : sorted(table.rows, by, down))

  function sort(column: number) {
    down = by === column && !down
    by = column
  }
</script>

<!-- It can be scrolled with the keys, so it has to be somewhere they can go. -->
<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
<div class="scroll" role="group" aria-label="Table" tabindex="0">
  <table>
    <thead>
      <tr>
        {#each ['Row', ...table.columns] as name, i (i)}
          <th aria-sort={by === i - 1 ? (down ? 'descending' : 'ascending') : 'none'}><button onclick={() => sort(i - 1)}>{name}<span aria-hidden="true">{by === i - 1 ? (down ? ' ↓' : ' ↑') : ''}</span></button></th>
        {/each}
      </tr>
    </thead>
    <tbody>
      {#each rows as { name, cells } (name)}
        <tr>
          <th scope="row">{name}</th>
          {#each cells as cell, i (i)}<td><Worth ones={cell} {panes} deep={false} /></td>{/each}
        </tr>
      {/each}
    </tbody>
  </table>
  {#if table.more}<p>There is more than fits here.</p>{/if}
</div>

<style>
  .scroll {
    overflow-x: auto;
    padding: 2px 20px 12px 58px;
  }

  .scroll:focus-visible {
    outline-offset: -2px;
  }

  table {
    border-collapse: collapse;
    background: var(--warm);
  }

  th,
  td {
    padding: 3px 12px;
    border: 1px solid var(--line);
    font-weight: 400;
    text-align: start;
    white-space: nowrap;
  }

  thead th {
    padding: 0;
    background: var(--deep);
  }

  tbody th {
    color: var(--quiet);
  }

  th button {
    width: 100%;
    min-height: 28px;
    border: 0;
    border-radius: 0;
    background: none;
    text-align: start;
  }

  p {
    padding-block-start: 6px;
    color: var(--quiet);
  }
</style>
