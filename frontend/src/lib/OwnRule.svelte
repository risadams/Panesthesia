<script lang="ts">
  import { Service as Panes } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
  import Fold from './Fold.svelte'

  interface Props {
    /** A pane that is on the site it is for. */
    pane: number
    /** What is picked, if anything is. */
    name: string
    added: () => void
    /** How many there are. */
    count: number
    /** Does something, and says so if it fails. */
    attempt: (work: Promise<unknown>) => void
  }

  const { pane, name, added, count, attempt }: Props = $props()

  // What is picked is the likeliest, until something else is typed.
  let typed = $state<string>()
  let from = $state<number | null>(null)
  let to = $state<number | null>(null)
  let lines = $state('')
  const selector = $derived(typed ?? name)

  async function add() {
    await Panes.AddRule(pane, selector, Math.round(from ?? 0), Math.round(to ?? 0), lines)
    lines = ''
    typed = undefined
    added()
  }
</script>

<Fold name="A rule of your own" says={count ? `${count} in Changes` : ''}>
  <form
    aria-label="A rule of your own"
    onsubmit={(event) => {
      event.preventDefault()
      attempt(add())
    }}
  >
    <label>Selector<input type="text" placeholder=".shelf" bind:value={() => selector, (text) => (typed = text)} autocomplete="off" autocapitalize="off" spellcheck="false" /></label>
    <div>
      <label>From<input type="number" min="0" placeholder="any width" bind:value={from} /></label>
      <label>To<input type="number" min="0" placeholder="any width" bind:value={to} /></label>
    </div>
    <label>Lines<input type="text" placeholder="color: red; gap: 8px" bind:value={lines} autocomplete="off" autocapitalize="off" spellcheck="false" /></label>
    <button disabled={!selector.trim() || !lines.trim()}>Add the rule</button>
  </form>
</Fold>

<style>
  form {
    display: grid;
    gap: 8px;
  }

  div {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 8px;
  }

  label {
    display: grid;
    gap: 2px;
    font-size: var(--small);
  }

  input:not([type='checkbox']) {
    width: 100%;
    min-width: 0;
    height: 30px;
    padding: 0 8px;
    font: 400 12px/20px var(--code);
  }

  button {
    justify-self: start;
  }
</style>
