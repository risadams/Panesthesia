<!-- What a phone takes of the page: its notch, the strip for swiping, the browser's bars and the keyboard.
     It is drawn over the page's picture and is never part of it. -->
<script lang="ts">
  import type { Pane } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
  import Icon from './Icon.svelte'

  interface Props {
    pane: Pane
    /** How large the page is drawn. */
    scale: number
    /** How much of it the keyboard covers. */
    keyboard: number
    putAway: () => void
  }

  const { pane, scale, keyboard, putAway }: Props = $props()

  // As Go tells the page (internal/panes/keyboard.go).
  const sideways = $derived(pane.width > pane.height)
  const notch = $derived((pane.notch ?? 0) * scale)
  const strip = $derived((sideways ? Math.trunc(((pane.strip ?? 0) * 3) / 5) : (pane.strip ?? 0)) * scale)
  const bars = $derived(pane.installed ? 0 : (pane.bars ?? 0) * scale)

  const ROWS = [10, 9, 9]
</script>

<div class="taken" style:height="{pane.height * scale}px">
  {#if notch > 0}
    <span class="edge {sideways ? 'left' : 'top'}" style:--size="{notch}px"><i></i></span>
    {#if sideways}<span class="edge right" style:--size="{notch}px"></span>{/if}
  {/if}
  {#if strip > 0 && !keyboard}<span class="edge bottom" style:--size="{strip}px"><i></i></span>{/if}
  {#if bars > 0 && !keyboard}<span class="bars" style:inset-block-end="{bars}px" title="The page ends here while the browser's bars are out"></span>{/if}
  {#if keyboard > 0}
    <!-- What is under it can't be pressed. -->
    <div class="keyboard" style:height="{keyboard * scale}px" role="group" aria-label="Keyboard of the {pane.width} by {pane.height} pane" onpointerdown={(event) => (event.preventDefault(), event.stopPropagation())}>
      <button class="small" onclick={putAway}><Icon name="close" size={14} /> Put it away</button>
      <div class="keys" aria-hidden="true">
        {#each ROWS as keys, row (row)}<span>{#each { length: keys }, key (key)}<i></i>{/each}</span>{/each}
        <span><i class="space"></i></span>
      </div>
    </div>
  {/if}
</div>

<style>
  .taken {
    position: absolute;
    inset: 0 0 auto;
    overflow: hidden;
    pointer-events: none;
  }

  .edge {
    position: absolute;
    display: grid;
    place-items: center;
    background: color-mix(in srgb, var(--accent) 14%, transparent);
  }

  .top,
  .bottom {
    inset-inline: 0;
    height: var(--size);
  }

  .top {
    top: 0;
  }

  .bottom {
    bottom: 0;
  }

  .left,
  .right {
    inset-block: 0;
    width: var(--size);
  }

  .left {
    left: 0;
  }

  .right {
    right: 0;
  }

  .edge i {
    border-radius: 99px;
    background: #111;
  }

  .top i {
    width: 32%;
    height: 60%;
  }

  .left i {
    width: 60%;
    height: 32%;
  }

  .bottom i {
    width: 36%;
    height: 4px;
  }

  .bars {
    position: absolute;
    inset-inline: 0;
    border-block-end: 1px dashed var(--accent);
  }

  .keyboard {
    position: absolute;
    inset-inline: 0;
    bottom: 0;
    display: flex;
    flex-direction: column;
    gap: 6px;
    padding: 6px;
    overflow: hidden;
    border-block-start: 1px solid var(--edge);
    background: var(--paper);
    color: var(--ink);
    pointer-events: auto;
  }

  .keyboard button {
    align-self: end;
  }

  .keys {
    display: grid;
    flex: 1;
    gap: 6px;
    min-height: 0;
  }

  .keys span {
    display: flex;
    justify-content: center;
    gap: 1%;
  }

  .keys i {
    width: 8.8%;
    border: 1px solid var(--line);
    border-radius: var(--corner);
  }

  .keys .space {
    width: 50%;
  }
</style>
