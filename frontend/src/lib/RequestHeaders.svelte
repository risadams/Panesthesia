<script lang="ts">
  import { untrack } from 'svelte'
  import { Service as Panes, type HeaderLine, type HeaderLines } from '../../bindings/github.com/risadams/panesthesia/internal/panes'

  interface Props {
    request: number
    pane: number
    /** Changes when more of it may have come. */
    stamp: unknown
  }

  const { request, pane, stamp }: Props = $props()

  let headers = $state.raw<HeaderLines>()
  let problem = $state('')
  async function look() {
    try {
      headers = await Panes.HeadersOf(request, pane)
      problem = ''
    } catch {
      problem = 'The page has loaded again, and this request has gone.'
    }
  }
  $effect(() => {
    void stamp
    void untrack(look)
  })

  // What was covered and was asked for. It is only here for as long as this is.
  let seen = $state<Record<string, string>>({})
  async function uncover(key: string, sent: boolean, name: string) {
    seen[key] = await Panes.Uncover(request, pane, sent, name)
  }
</script>

{#snippet list(title: string, all: HeaderLine[], sent: boolean)}
  <h4>{title}</h4>
  {#if all.length === 0}
    <p>None that the browser tells of.</p>
  {:else}
    <dl>
      {#each all as { name, value, covered } (name)}
        {@const key = `${sent} ${name}`}
        <dt>{name}</dt>
        <dd>
          {#if !covered}{value}{:else if key in seen}{seen[key] || '(empty)'}
            <button aria-label="Cover {name}" onclick={() => delete seen[key]}>Cover</button>
          {:else}<button aria-label="Show {name}" title="It may sign someone in" onclick={() => void uncover(key, sent, name)}>Show</button>{/if}
        </dd>
      {/each}
    </dl>
  {/if}
{/snippet}

<div class="headers" role="group" aria-label="Headers">
  {#if problem}
    <p>{problem}</p>
  {:else if headers}
    {@render list('Sent', headers.sent ?? [], true)}
    {@render list('Answered', headers.got ?? [], false)}
  {/if}
</div>

<style>
  .headers {
    margin: 4px 0 12px;
    padding: 8px 12px;
    border: 1px solid var(--line);
    background: var(--paper);
  }

  h4 {
    margin: 0 0 4px;
    font: 500 var(--small)/20px var(--reading);
  }

  dl {
    display: grid;
    grid-template-columns: minmax(100px, max-content) minmax(0, 1fr);
    gap: 2px 16px;
    margin: 0 0 8px;
  }

  dt {
    color: var(--quiet);
    overflow-wrap: anywhere;
  }

  dd {
    margin: 0;
    overflow-wrap: anywhere;
    white-space: pre-line;
  }

  button {
    min-height: 24px;
    padding: 0 8px;
    font: inherit;
  }
</style>
