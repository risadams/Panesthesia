<script lang="ts">
  import Icon from './Icon.svelte'
  import { Clipboard } from '@wailsio/runtime'
  import { Service as Agent, type State } from '../../bindings/github.com/risadams/panesthesia/internal/agent'

  interface Props {
    agent: State
    /** Closes the panel. The agent stays as it is. */
    close: () => void
    /** Does something, and says so if it fails. */
    attempt: (work: Promise<unknown>) => void
  }

  const { agent, close, attempt }: Props = $props()

  const STATES: Record<string, string> = { doing: 'Going on', done: '', tried: 'Being tried', kept: 'Kept', undone: 'Undone' }
  const time = new Intl.DateTimeFormat(undefined, { hour: '2-digit', minute: '2-digit', second: '2-digit' })

  let copied = $state('')
  async function copy(text: string) {
    await Clipboard.SetText(text)
    copied = text
  }
</script>

<section class="bench" aria-label="Agent">
  <header>
    <h2>Agent</h2>
    <span class="quiet">Nothing it does here changes a file</span>
    <button class="icon" aria-label="Close" title="Close" onclick={close}><Icon name="fold" /></button>
  </header>
  <div class="columns">
    <div>
      {#if agent.on}
        <p>
          {#if agent.agent}
            {agent.agent} is connected. It can read every page that is open here, and try CSS. It has to ask before it opens another site.
          {:else}
            Nothing has connected yet. To connect Claude Code, run this in your project's folder:
          {/if}
        </p>
        {#if !agent.agent}
          <pre data-stop tabindex="-1">{agent.command}</pre>
          <button onclick={() => attempt(copy(agent.command))}>{copied === agent.command ? 'Copied' : 'Copy the command'}</button>
          <p>If it says there is one already, run <code>claude mcp remove panesthesia</code> first. For another agent, use {agent.address} with the token as a bearer token.</p>
        {/if}
        <button onclick={() => attempt(Agent.Stop())}>Stop the agent</button>
      {:else}
        <p>
          A coding agent that you already use, such as Claude Code, can work in the panes. It can read every page that is open here, take pictures, and try CSS. It can't press or type,
          and nothing it does here changes a file.
        </p>
        <p>A page may hold words that are meant to mislead it, so only turn this on for sites that you trust.</p>
        <button class="main" onclick={() => attempt(Agent.TurnOn())}>Let an agent connect</button>
      {/if}

    </div>
    <div>
      <h3>What it did</h3>
      {#if agent.did?.length}
        <ol reversed>
          {#each agent.did.toReversed() as { id, at, what, state, problem, why, css } (id)}
            <li value={id}>
              <time datetime={new Date(at).toISOString()}>{time.format(at)}</time>
              {what}{why && `: ${why}`}
              <strong class:failed={state === 'failed'}>{state === 'failed' ? `Failed: ${problem}` : STATES[state]}</strong>
              {#if css}
                <details>
                  <summary>CSS</summary>
                  <pre>{css}</pre>
                  <button onclick={() => attempt(copy(css))}>{copied === css ? 'Copied' : 'Copy'}</button>
                </details>
              {/if}
              {#if state === 'tried'}<button aria-label="Keep change {id}" onclick={() => attempt(Agent.Keep(id))}>Keep</button>{/if}
              {#if state === 'tried' || state === 'kept'}<button aria-label="Undo change {id}" onclick={() => attempt(Agent.Undo(id))}>Undo</button>{/if}
            </li>
          {/each}
        </ol>
      {:else}
        <p class="quiet">Nothing yet.</p>
      {/if}
    </div>
  </div>
</section>

<style>
  .bench {
    display: flex;
    flex-direction: column;
    height: min(380px, 45dvh);
    border-block-start: 1px solid var(--edge);
    background: var(--warm);
  }

  header {
    display: flex;
    flex: none;
    align-items: center;
    gap: 16px;
    height: 48px;
    padding-inline: 20px 12px;
    border-block-end: 1px solid var(--line);
  }

  header button {
    margin-inline-start: auto;
  }

  .quiet {
    color: var(--quiet);
  }

  .columns {
    display: grid;
    flex: 1;
    grid-template-columns: minmax(0, 1fr) minmax(0, 1.4fr);
    min-height: 0;
  }

  .columns > div {
    display: flex;
    flex-direction: column;
    gap: 12px;
    padding: 14px 20px 20px;
    overflow: auto;
  }

  .columns > div + div {
    border-inline-start: 1px solid var(--line);
  }

  .columns > div > button {
    align-self: start;
  }

  code {
    overflow-wrap: anywhere;
  }

  pre {
    max-height: 12em;
    margin: 0;
    padding: 10px;
    overflow: auto;
    border: 1px solid var(--edge);
    border-radius: 4px;
    background: var(--paper);
    white-space: pre-wrap;
    overflow-wrap: anywhere;
    user-select: text;
  }

  ol {
    display: grid;
    gap: 12px;
    margin: 0;
    padding: 0;
    list-style: none;
  }

  li {
    padding-block-start: 12px;
    border-block-start: 1px dashed var(--line);
    overflow-wrap: anywhere;
  }

  time {
    color: var(--quiet);
    font: 400 12px/22px var(--code);
  }

  strong {
    display: block;
    font-weight: 500;
  }

  .failed {
    color: var(--wrong);
  }

  details {
    margin-block: 4px 8px;
  }

  details pre {
    margin-block: 6px;
  }
</style>
