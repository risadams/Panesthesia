<!-- Where a script is typed: with the names that could come next, and what it comes to so far. -->
<script lang="ts">
  import { tick } from 'svelte'
  import { Service as Panes, type Name, type Outcome, type Pane } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
  import Coloured from './Coloured.svelte'
  import { newestOnly } from './input'
  import { ways } from './logging.svelte'
  import { given, typing, wordsLike, type Typing } from './script'
  import type { One } from './values'
  import Worth from './Worth.svelte'

  interface Props {
    panes: Pane[]
    /** The pane that has the canvas to itself, if one has. */
    focus?: number
    run: (script: string) => void
  }

  const { panes, focus, run }: Props = $props()

  let field: HTMLTextAreaElement
  let script = $state('')
  let caret = $state(0)

  interface Option {
    name: string
    /** Which panes have it, if some don't, or where it is from. */
    note: string
    ones: One[]
    /** Where what it takes the place of begins. */
    from: number
  }
  let listed = $state(false)
  let chosen = $state(0)
  let moved = false
  let found = $state.raw<{ of: string; from: number; names: Name[] }>()
  const now = $derived(typing(script, caret))
  const been = $state<string[]>([])

  const like = (name: string, part: string) => name !== part && name.toLowerCase().includes(part.toLowerCase())
  const options = $derived.by((): Option[] => {
    if (!listed) return []
    const all: Option[] = []
    if (now) {
      const { of, part, from } = now
      const add = (name: string, note: string, ones: One[] = []) => {
        if (like(name, part) && !all.some((one) => one.name === name)) all.push({ name, note, ones, from })
      }
      if (!of) for (const name of given(script)) if (name.startsWith(part)) add(name, 'in this script')
      if (found?.of === of && found.from === from)
        for (const { name, panes: some, values } of found.names) {
          const has = panes.filter(({ id }) => some?.includes(id)).map(({ width }) => width)
          add(name, has.length ? `only ${has.join(', ')}` : '', (values ?? []).map(({ pane, value }) => ({ pane, value, held: 0 })))
        }
      if (!of) for (const word of wordsLike(part)) add(word, 'JavaScript')
    }
    const before = script.trim() && caret === script.length ? been.filter((one) => one !== script && one.startsWith(script)) : []
    return [...all.slice(0, 40), ...before.slice(-3).reverse().map((name) => ({ name, note: 'ran before', ones: [], from: 0 }))]
  })
  const at = $derived(Math.min(chosen, options.length - 1))
  /** The rest of what is chosen, after what was typed. */
  const rest = $derived.by(() => {
    const option = options[at]
    const part = option && script.slice(option.from)
    return option && caret === script.length && option.name.startsWith(part) ? option.name.slice(part.length) : ''
  })

  const ask = newestOnly(async ({ of, part, from }: Typing) => {
    const names = (await Panes.Names(of, part)) ?? []
    found = { of, from, names }
  })
  function typed() {
    caret = field.selectionStart
    listed = true
    chosen = 0
    moved = false
    if (now) ask(now)
  }
  function follow() {
    if (field.selectionStart === caret) return
    caret = field.selectionStart
    listed = false
  }

  async function write(to: string, place = to.length) {
    script = to
    caret = place
    listed = false
    await tick()
    field.focus()
    field.setSelectionRange(place, place)
  }
  function take({ name, from }: Option) {
    const after = from === 0 && name.length > caret && name.startsWith(script) ? '' : script.slice(caret).replace(/^[\p{L}\p{N}_$]+/u, '')
    void write(script.slice(0, from) + name + after, from + name.length)
  }

  let back = 0
  function go(event?: Event) {
    event?.preventDefault()
    if (!script.trim()) return
    if (been.at(-1) !== script) been.push(script)
    back = been.length
    run(script)
    void write('')
  }

  function keys(event: KeyboardEvent) {
    if (event.isComposing || event.ctrlKey || event.metaKey || event.altKey) return
    const list = options.length > 0
    const step = { ArrowUp: -1, ArrowDown: 1 }[event.key]
    if (event.key === 'Tab' && list && !event.shiftKey) take(options[at])
    else if (event.key === 'Escape' && list) {
      event.stopPropagation()
      listed = false
    } else if (step && !event.shiftKey && list) {
      chosen = (at + step + options.length) % options.length
      moved = true
    } else if (step && !event.shiftKey && !(step < 0 ? script.slice(0, field.selectionStart) : script.slice(field.selectionEnd)).includes('\n')) {
      // The arrows go through what was run before.
      back = Math.min(been.length, Math.max(0, back + step))
      void write(been[back] ?? '')
    } else if (event.key === 'Enter' && !event.shiftKey) {
      if (list && moved) take(options[at])
      else go()
    } else return
    event.preventDefault()
  }

  let tried = $state.raw<{ script: string; all: Outcome[] }>()
  const attempt = newestOnly(async (script: string) => {
    tried = { script, all: (await Panes.Ahead(script)) ?? [] }
  })
  $effect(() => {
    const wanted = script
    if (!ways.ahead || !wanted.trim()) return
    const wait = setTimeout(() => attempt(wanted), 120)
    return () => clearTimeout(wait)
  })
  const ahead = $derived(ways.ahead && script.trim() && tried?.script === script ? tried.all : undefined)
  const comes = $derived<One[]>(
    ahead?.some(({ value }) => value)
      ? ahead.flatMap(({ pane, value, says, text }) => (value ? [{ pane, value, held: 0 }] : says === 'wrong' ? [{ pane, value: { kind: 'error', text, style: '', inside: [], more: false, held: 0 }, held: 0 }] : []))
      : [],
  )

  function sight(option: HTMLElement) {
    $effect(() => {
      if (option.id === `name-${at}`) option.scrollIntoView({ block: 'nearest' })
    })
  }
</script>

<form onsubmit={go}>
  {#if options.length}
    <div class="names">
      <ul id="names" role="listbox" aria-label="What could come next">
        {#each options as option, i (`${option.from} ${option.name}`)}
          <!-- The field has the keys for these. -->
          <!-- svelte-ignore a11y_click_events_have_key_events -->
          <li id="name-{i}" role="option" aria-selected={i === at} onpointerdown={(event) => event.preventDefault()} onclick={() => take(option)} {@attach sight}>
            <span class="option">{option.name}</span>
            {#if option.note}<span class="note">{option.note}</span>{/if}
            <span class="worth"><Worth ones={option.ones} {panes} deep={false} /></span>
          </li>
        {/each}
      </ul>
      <p><kbd>Tab</kbd> takes it <kbd>↑</kbd> <kbd>↓</kbd> choose <kbd>Esc</kbd> closes</p>
    </div>
  {/if}
  <div class="line">
    <div class="field">
      <div>
        <pre aria-hidden="true"><Coloured text={script} /><span class="rest">{rest}</span>&#8203;</pre>
        <textarea
          data-stop
          aria-label="Script"
          placeholder="document.title"
          rows="1"
          autocomplete="off"
          autocapitalize="off"
          spellcheck="false"
          aria-autocomplete="list"
          aria-controls={options.length ? 'names' : undefined}
          aria-activedescendant={options.length ? `name-${at}` : undefined}
          aria-describedby="ahead"
          bind:this={field}
          bind:value={script}
          oninput={typed}
          onkeydown={keys}
          onkeyup={follow}
          onpointerup={follow}
          onblur={() => (listed = false)}></textarea>
      </div>
    </div>
    <button class="main" disabled={panes.length === 0}>{focus ? 'Run in this pane' : 'Run in every pane'}</button>
  </div>
  <div class="ahead" id="ahead" role="status">
    {#if comes.length}
      Comes to <Worth ones={comes} {panes} merge={false} />
    {:else if ahead?.some(({ says }) => says === 'may change')}
      This may change the page, so it only runs when you press Enter.
    {:else if !script}
      <kbd>Enter</kbd> runs it <kbd>Shift</kbd> <kbd>Enter</kbd> starts a new line <span class="wide"><kbd>↑</kbd> what you ran before</span>
    {/if}
  </div>
</form>

<style>
  form {
    position: relative;
    flex: none;
    padding: 8px 20px 6px;
    border-block-start: 1px solid var(--line);
    background: var(--warm);
  }

  .line {
    display: flex;
    gap: 8px;
    align-items: flex-end;
  }

  .line button {
    min-height: 36px;
  }

  .field {
    box-sizing: border-box;
    flex: 1;
    min-width: 0;
    max-height: 178px;
    overflow: auto;
    border: var(--stroke) solid var(--edge);
    border-radius: var(--corner);
    background: var(--paper);
  }

  .field:focus-within {
    outline: var(--focus) var(--accent);
    outline-offset: 1px;
  }

  .field > div {
    position: relative;
  }

  pre,
  textarea {
    box-sizing: border-box;
    width: 100%;
    min-height: 34px;
    margin: 0;
    padding: 7px 10px;
    border: 0;
    font: 400 14px/20px var(--code);
    font-variant-ligatures: none;
    letter-spacing: normal;
    white-space: pre-wrap;
    overflow-wrap: anywhere;
    tab-size: 2;
  }

  /* What is typed is written under the field, in colour, and the field itself only has the caret. */
  textarea {
    position: absolute;
    inset: 0;
    height: 100%;
    overflow: hidden;
    outline: 0;
    background: none;
    color: transparent;
    caret-color: var(--ink);
    resize: none;
  }

  textarea::placeholder {
    color: var(--quiet);
    opacity: 1;
  }

  .rest {
    color: var(--quiet);
  }

  .ahead {
    min-height: 24px;
    padding-block-start: 4px;
    overflow: hidden;
    color: var(--quiet);
    font: 400 13px/22px var(--code);
    overflow-wrap: anywhere;
  }

  .ahead kbd:first-child,
  .names p kbd:first-child {
    margin-inline-start: 0;
  }

  .names {
    position: absolute;
    z-index: 3;
    inset-block-end: calc(100% - 6px);
    inset-inline-start: 20px;
    box-sizing: border-box;
    width: min(600px, 100% - 40px);
    overflow: hidden;
    border: var(--stroke) solid var(--edge);
    border-radius: var(--corner-large);
    background: var(--paper);
    box-shadow: 0 10px 36px #0004;
  }

  ul {
    max-height: 252px;
    margin: 0;
    padding: 4px 0;
    overflow: auto;
    list-style: none;
  }

  li {
    display: flex;
    gap: 10px;
    align-items: center;
    min-height: 28px;
    padding: 0 12px;
    font: 400 14px/20px var(--code);
    cursor: default;
  }

  li:hover {
    background: var(--warm);
  }

  li[aria-selected='true'] {
    background: var(--deep);
    box-shadow: inset 3px 0 var(--accent);
  }

  .option {
    flex: 0 1 auto;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .note {
    flex: none;
    color: var(--waiting);
    font-size: 12px;
  }

  .worth {
    flex: 1 1 0;
    min-width: 0;
    overflow: hidden;
    text-align: end;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .names p {
    padding: 5px 12px;
    border-block-start: 1px solid var(--line);
    background: var(--warm);
    color: var(--quiet);
    font: 400 12px/20px var(--reading);
  }

  @container bench (max-width: 700px) {
    .wide {
      display: none;
    }
  }
</style>
