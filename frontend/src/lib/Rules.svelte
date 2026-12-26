<script lang="ts">
  import { Service as Panes, type Declaration, type Ruled } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
  import { tick, untrack } from 'svelte'
  import { overruled } from './inspect'

  interface Props {
    /** The pane whose rules these are. */
    pane: number
    /** Changes when the rules may have. */
    stamp: string
    /** Does something, and says so if it fails. */
    attempt: (work: Promise<unknown>) => void
  }

  const { pane, stamp, attempt }: Props = $props()

  let rules = $state.raw<Ruled[]>([])
  const over = $derived(overruled(rules))
  let asked = 0
  async function look() {
    const now = ++asked
    const all = (await Panes.Rules(pane).catch(() => [])) ?? []
    if (now === asked) rules = all
  }
  // An element that only moves has a new shape many times a second, and the same rules.
  const wanted = $derived(`${pane} ${stamp}`)
  $effect(() => {
    void wanted
    void untrack(look)
  })

  // The line that is being written: which rule's, and which of its lines, or -1 for a new one.
  let writing = $state<{ rule: number; line: number }>()
  let draft = $state('')
  let field = $state<HTMLInputElement>()
  const textOf = ({ name, value }: Declaration) => `${name}: ${value}`

  async function write(rule: number, line: number, text: string) {
    writing = { rule, line }
    draft = text
    await tick()
    field?.select()
  }

  function change(rule: number, line: number, text: string, off: boolean) {
    attempt(
      Panes.Edit(pane, rules[rule].where, { line, text, off }).finally(look),
    )
  }

  function done(keep: boolean) {
    if (!writing) return
    const { rule, line } = writing
    writing = undefined
    const was = rules[rule]?.declarations?.[line]
    const text = draft.trim()
    if (keep && rules[rule] && text !== (was ? textOf(was) : '')) change(rule, line, text, was?.off ?? false)
  }

  function keys(event: KeyboardEvent) {
    if (event.isComposing) return
    if (event.key === 'Enter') done(true)
    if (event.key === 'Escape') done(false)
  }

  const isColour = (value: string) => CSS.supports('color', value) && !/^(inherit|initial|unset|revert|revert-layer|currentcolor)$/i.test(value)
</script>

{#snippet input(name: string)}
  <input bind:this={field} bind:value={draft} type="text" aria-label={name} placeholder="color: red" spellcheck="false" autocomplete="off" onkeydown={keys} onblur={() => done(true)} />
{/snippet}

{#each rules as { selector, file, address, line, around, fixed, declarations }, i (i)}
  <div class="rule" role="group" aria-label={selector}>
    <span class="from" title={address || undefined}>{file}{line ? `:${line}` : ''}</span>
    {#each around ?? [] as part, at (at)}<div class="around">{part}</div>{/each}
    <div class="selector">{selector} &lbrace;</div>
    {#each declarations ?? [] as one, at (at)}
      <div class="line" class:off={one.off} class:over={over.has(`${i} ${at}`)}>
        <input
          type="checkbox"
          checked={!one.off}
          disabled={fixed}
          aria-label="Use {textOf(one)}"
          onchange={() => change(i, at, textOf(one), !one.off)}
        />
        {#if writing?.rule === i && writing.line === at}
          {@render input('Line')}
        {:else}
          <button
            disabled={fixed}
            title={one.wrong ? "The browser doesn't understand this" : over.has(`${i} ${at}`) ? 'Another line has more say' : undefined}
            onclick={() => write(i, at, textOf(one))}
          >
            {#if isColour(one.value)}<i style:background={one.value}></i>{/if}<span class:wrong={one.wrong}>{textOf(one)};</span>
          </button>
        {/if}
      </div>
    {/each}
    {#if writing?.rule === i && writing.line === -1}
      <div class="line new">{@render input('New line')}</div>
    {/if}
    <div class="selector">
      &rbrace;{#if fixed}<small>Can't be changed here</small>{:else}<button class="add" aria-label="Add a line to {selector}" onclick={() => write(i, -1, '')}>Add a line</button>{/if}
    </div>
  </div>
{:else}
  <p>None of the site's own CSS is about it.</p>
{/each}

<style>
  .rule {
    margin-block-end: 12px;
    font: 400 12px/20px var(--code);
    overflow-wrap: anywhere;
  }

  .from {
    float: inline-end;
    margin-inline-start: 8px;
    color: var(--quiet);
  }

  .around {
    color: var(--quiet);
  }

  .selector {
    display: flex;
    gap: 12px;
    align-items: center;
  }

  .rule button {
    min-width: 0;
    min-height: 24px;
    padding: 0 4px;
    border-color: transparent;
    background: none;
    font: inherit;
    text-align: start;
    white-space: normal;
  }

  .rule button:hover:not(:disabled) {
    border-color: var(--edge);
  }

  .rule button:disabled {
    color: inherit;
    opacity: 1;
  }

  .rule .add,
  small {
    color: var(--quiet);
    font-size: 12px;
  }

  .line {
    display: flex;
    gap: 4px;
    align-items: center;
    padding-inline-start: 8px;
  }

  .line.new {
    padding-inline-start: 28px;
  }

  .off span,
  .over span {
    color: var(--quiet);
    text-decoration: line-through;
  }

  .wrong {
    color: var(--wrong);
  }

  i {
    display: inline-block;
    width: 10px;
    height: 10px;
    margin-inline-end: 6px;
    border: var(--stroke) solid var(--edge);
  }

  input[type='checkbox'] {
    flex: none;
  }

  input[type='text'] {
    flex: 1;
    min-width: 0;
    height: 24px;
    padding: 0 4px;
    font: inherit;
  }
</style>
