<script module lang="ts">
  // They are kept while the inspector is closed, and not after the app is.
  export const colours = $state({ texts: ['', ''] })
</script>

<script lang="ts">
  import { Clipboard } from '@wailsio/runtime'
  import { contrast, enough, ratioOf, read, WAYS } from './colour'
  import Icon from './Icon.svelte'

  interface Props {
    /** Which of the two the next press in a pane is for, if it is for one. */
    taking: number | undefined
    take: (which: number | undefined) => void
    /** Does something, and says so if it fails. */
    attempt: (work: Promise<unknown>) => void
  }

  const { taking, take, attempt }: Props = $props()

  const NAMES = ['Colour', 'Beside it']
  const all = $derived(colours.texts.map(read))
  const ratio = $derived(all[0] && all[1] ? contrast(all[0], all[1]) : undefined)
  let copied = $state('')
  async function copy(text: string) {
    await Clipboard.SetText(text)
    copied = text
  }
</script>

<section aria-label="Colours">
  <h3>Colours</h3>
  {#each NAMES as name, which (which)}
    {@const colour = all[which]}
    <div class="one">
      <i style:background={colour ? WAYS.hex(colour) : 'none'}></i>
      <input type="text" aria-label={name} placeholder={which ? 'Another, for the contrast' : '#c0392b'} bind:value={colours.texts[which]} spellcheck="false" autocomplete="off" />
      <button aria-label="{name}, from a pane" title="Press anywhere in a pane" aria-pressed={taking === which} onclick={() => take(taking === which ? undefined : which)}><Icon name="drop" size={16} />Pick</button>
    </div>
    {#if colour}
      <div class="ways" role="group" aria-label="Copy {name.toLowerCase()} as">
        {#each Object.entries(WAYS) as [way, write] (way)}
          <button aria-label="Copy as {way}" title="Copy as {way}" onclick={() => attempt(copy(write(colour)))}>{copied === write(colour) ? 'Copied' : write(colour)}</button>
        {/each}
      </div>
    {:else if colours.texts[which].trim()}
      <p class="wrong">That isn't a colour that covers what's behind it.</p>
    {/if}
  {/each}
  {#if ratio}<p role="status"><b>{ratioOf(ratio)}</b> {enough(ratio)}.</p>{/if}
</section>

<style>
  section {
    padding: 12px 16px;
    border-block-end: 1px solid var(--line);
  }

  h3 {
    margin-block-end: 6px;
  }

  .one {
    display: flex;
    gap: 8px;
    align-items: center;
    margin-block-start: 6px;
  }

  i {
    flex: none;
    width: 28px;
    height: 28px;
    border: var(--stroke) solid var(--edge);
    border-radius: var(--corner);
  }

  input[type='text'] {
    flex: 1;
    min-width: 0;
    height: 30px;
    padding: 0 8px;
    font: 400 12px/20px var(--code);
  }

  .one button {
    display: flex;
    gap: 6px;
    align-items: center;
    min-height: 30px;
    padding-inline: 10px;
  }

  [aria-pressed='true'] {
    background: var(--ink);
    color: var(--paper);
  }

  .ways {
    display: flex;
    flex-wrap: wrap;
    gap: 4px;
    margin: 4px 0 0 36px;
  }

  .ways button {
    min-height: 24px;
    padding: 0 6px;
    font: 400 12px/20px var(--code);
  }

  p {
    margin-block-start: 8px;
  }

  .wrong {
    color: var(--wrong);
  }
</style>
