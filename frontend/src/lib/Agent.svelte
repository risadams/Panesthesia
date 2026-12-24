<script lang="ts">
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

<aside aria-label="Agent">
  <h2>Agent</h2>
  <button onclick={close}>Close</button>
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
    <button onclick={() => attempt(Agent.TurnOn())}>Let an agent connect</button>
  {/if}

  {#if agent.did?.length}
    <h3>What it did</h3>
    <ol reversed>
      {#each agent.did.toReversed() as { id, at, what, state, problem, why, css } (id)}
        <li value={id}>
          <time datetime={new Date(at).toISOString()}>{time.format(at)}</time>
          {what}{why && `: ${why}`}
          <strong>{state === 'failed' ? `Failed: ${problem}` : STATES[state]}</strong>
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
  {/if}
</aside>

<style>
  pre {
    overflow: auto;
    max-height: 12em;
    white-space: pre-wrap;
    overflow-wrap: anywhere;
    user-select: text;
  }
</style>
