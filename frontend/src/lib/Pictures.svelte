<!-- Pictures of the panes: to copy, to draw on and to save. And films. -->
<script lang="ts">
  import type { Pane } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
  import { nameOf } from './devices'

  interface Props {
    /** The pane that they are of. */
    pane: Pane
    /** What is picked, if it shows in that pane. */
    element?: string
    /** Whether the next press in a pane picks another. */
    aiming: boolean
    aim: (on: boolean) => void
    /** Whether a picture is being taken. */
    picturing: boolean
    /** Saves a picture of a pane's whole page, or of every pane's. */
    picture: (id?: number) => void
    copy: (element: boolean) => void
    mark: (element: boolean) => void
    /** Whether the panes are being recorded, or a recording waits to be saved. */
    recording: boolean
    /** Records a pane, or every pane. */
    record: (id?: number) => void
  }

  const { pane, element, aiming, aim, picturing, picture, copy, mark, recording, record }: Props = $props()
</script>

<div class="all">
  <section aria-labelledby="sight">
    <h3 id="sight">What is in sight</h3>
    <p>{nameOf(pane)}, as it is now.</p>
    <div class="does">
      <button class="main" disabled={picturing} onclick={() => copy(false)}>Copy</button>
      <button disabled={picturing} onclick={() => mark(false)}>Mark it first</button>
    </div>
  </section>
  <section aria-labelledby="element">
    <h3 id="element">The picked element</h3>
    <p>{#if element}<code>{element}</code>, all of it.{:else if aiming}Press anything in a pane.{:else}Any part of the page, by itself.{/if}</p>
    <div class="does">
      <button aria-pressed={aiming} onclick={() => aim(!aiming)}>{element ? 'Pick another' : 'Pick one'}</button>
      <button disabled={picturing || !element} onclick={() => copy(true)}>Copy</button>
      <button disabled={picturing || !element} onclick={() => mark(true)}>Mark it first</button>
    </div>
  </section>
  <section aria-labelledby="whole">
    <h3 id="whole">Save the whole page</h3>
    <p>From top to bottom, as a file.</p>
    <div class="group" role="group" aria-labelledby="whole">
      <button disabled={picturing} onclick={() => picture(pane.id)}>{pane.width}</button>
      <button disabled={picturing} onclick={() => picture()}>Every pane</button>
    </div>
  </section>
  <section aria-labelledby="record">
    <h3 id="record">Record</h3>
    <p>A film of what you do, for ten minutes at most. The strip at the bottom ends it.</p>
    <div class="group" role="group" aria-labelledby="record">
      <button disabled={recording} onclick={() => record(pane.id)}>{pane.width}</button>
      <button disabled={recording} onclick={() => record()}>Every pane</button>
    </div>
  </section>
</div>

<style>
  .all {
    display: grid;
    flex: 1;
    grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
    gap: 20px 32px;
    align-content: start;
    padding: 16px 20px;
    overflow: auto;
    background: var(--paper);
  }

  p {
    margin-block: 2px 10px;
    color: var(--quiet);
  }

  code {
    color: var(--ink);
    font: 400 12px/20px var(--code);
  }

  .does {
    display: flex;
    gap: 8px;
  }

  .group {
    width: fit-content;
  }
</style>
