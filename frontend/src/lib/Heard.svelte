<!-- What the browser tells a screen reader about the picked element. -->
<script lang="ts">
  import { untrack } from 'svelte'
  import Fold from './Fold.svelte'
  import { Service as Panes, type Heard } from '../../bindings/github.com/risadams/panesthesia/internal/panes'

  interface Props {
    pane: number
    /** Changes when the element may be another, or look different. */
    stamp: string
  }

  const { pane, stamp }: Props = $props()

  let heard = $state.raw<Heard>()
  let asked = 0
  async function ask() {
    const now = ++asked
    const got = await Panes.Heard(pane).catch(() => undefined)
    if (now === asked) heard = got
  }
  const wanted = $derived(`${pane} ${stamp}`)
  $effect(() => {
    void wanted
    void untrack(ask)
  })

  // Why it is told nothing, by the browser's names for that.
  const LEFT: Record<string, string> = {
    uninteresting: 'It only holds other things, and has nothing to say itself',
    ariaHiddenElement: 'Its aria-hidden hides it',
    ariaHiddenSubtree: 'It is in something with aria-hidden',
    presentationalRole: 'Its role says that it means nothing',
    emptyAlt: 'Its alt is empty, so it only decorates',
    emptyText: 'It has no words',
    inertElement: 'It is inert',
    inertSubtree: 'It is in something inert',
    notRendered: "It isn't shown",
    notVisible: "It can't be seen",
    activeModalDialog: 'A dialog is open over the page',
    labelFor: 'It is read as the name of its field',
    labelContainer: 'It is read as the name of its field',
    staticTextUsedAsNameFor: 'It is read as the name of something else',
    probablyPresentational: 'The browser takes it to mean nothing',
  }
  const FROM: Record<string, string> = { contents: 'its words', label: 'its label', labelfor: 'its label', labelwrapped: 'its label', alt: 'its alt', title: 'its title', placeholder: 'its placeholder', legend: 'its legend', tablecaption: 'its caption', figcaption: 'its caption' }
  // Those that say nothing without a name.
  const NAMED = /^(button|link|textbox|searchbox|combobox|listbox|checkbox|radio|switch|slider|spinbutton|tab|menuitem|menuitemcheckbox|menuitemradio|image|img|dialog|alertdialog|iframe)$/i

  const nameless = $derived(!!heard && !heard.left && !heard.name && NAMED.test(heard.role))
  const says = $derived(!heard || heard.left ? 'nothing' : heard.name ? `${heard.role}, “${heard.name}”` : nameless ? `${heard.role} without a name` : heard.role)
</script>

{#if heard && !heard.problem}
  <Fold name="What a screen reader is told" {says} wrong={nameless}>
    {#if heard.left}
      <p>Nothing. {LEFT[heard.left] ?? 'The browser leaves it out'}.</p>
    {:else}
      <dl>
        <dt>What it is</dt>
        <dd><code>{heard.role}</code></dd>
        <dt>Its name</dt>
        {#if heard.name}
          <dd><q>{heard.name}</q>{#if heard.from}<span>from {FROM[heard.from] ?? heard.from}</span>{/if}</dd>
        {:else}
          <dd class:wrong={nameless}>None{nameless ? ', and it needs one' : ''}</dd>
        {/if}
        {#if heard.about}<dt>More about it</dt><dd><q>{heard.about}</q></dd>{/if}
        {#if heard.value}<dt>What is in it</dt><dd><q>{heard.value}</q></dd>{/if}
        {#if heard.states?.length}<dt>How it is</dt><dd>{heard.states.join(', ')}</dd>{/if}
      </dl>
    {/if}
  </Fold>
{/if}

<style>
  p {
    margin: 0;
  }

  dl {
    display: grid;
    grid-template-columns: auto minmax(0, 1fr);
    gap: 4px 12px;
    margin: 0;
  }

  dt,
  span {
    color: var(--quiet);
  }

  dd {
    margin: 0;
    overflow-wrap: anywhere;
  }

  span {
    margin-inline-start: 6px;
  }

  code {
    font: 400 12px/20px var(--code);
  }

  .wrong {
    color: var(--wrong);
    font-weight: 500;
  }
</style>
