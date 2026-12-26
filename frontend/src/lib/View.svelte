<!-- How the pages are seen, what is drawn on them, and what their layout is tried with. -->
<script module lang="ts">
  export interface Seen {
    /** How the pages are seen. */
    sight: string
    see: (sight: string) => void
    /** How strong that is, from 10 to 100, if it can be weaker or stronger. */
    strength: number
    strengthen: (to: number) => void
    /** What is drawn over the pages. */
    drawn: string[]
    draw: (kind: string) => void
    /** What the pages are tried with. */
    strained: string[]
    strain: (kind: string) => void
    /** Whether text needs the stricter contrast. */
    strict: boolean
    strictly: (on: boolean) => void
  }
</script>

<script lang="ts">
  import { MARKS, SIGHTS, STRAINS } from './check'

  const { sight, see, strength, strengthen, drawn, draw, strained, strain, strict, strictly }: Seen = $props()
</script>

{#snippet choice(name: string, about: string, on: boolean, flip: () => void)}
  <label class="one"><input type="checkbox" aria-label={name} checked={on} onchange={flip} /><span>{name}<small>{about}</small></span></label>
{/snippet}

<div class="all">
  <section>
    <h3>See the pages</h3>
    <select aria-label="See the pages" value={sight} onchange={({ currentTarget }) => see(currentTarget.value)}>
      {#each Object.entries(SIGHTS) as [key, { name }] (key)}<option value={key}>{name}</option>{/each}
    </select>
    <p>{SIGHTS[sight].about || 'Pick a way of seeing, and every pane shows it'}.</p>
    {#if SIGHTS[sight].drawn}
      <label class="strength">How strong <input type="range" min="10" max="100" step="10" value={strength} aria-valuetext="{strength}%" oninput={({ currentTarget }) => strengthen(currentTarget.valueAsNumber)} /></label>
    {/if}
  </section>
  <section role="group" aria-labelledby="drawn">
    <h3 id="drawn">Draw on the pages</h3>
    {#each MARKS as { kind, name, about } (kind)}{@render choice(name, about, drawn.includes(kind), () => draw(kind))}{/each}
    {@render choice('Text needs 7:1', 'And large text 4.5:1, by WCAG 1.4.6. Found goes by it too', strict, () => strictly(!strict))}
  </section>
  <section role="group" aria-labelledby="strained">
    <h3 id="strained">Strain the layout</h3>
    {#each STRAINS as { kind, name, about } (kind)}{@render choice(name, about, strained.includes(kind), () => strain(kind))}{/each}
  </section>
</div>

<style>
  .all {
    display: flex;
    flex: 1;
    flex-wrap: wrap;
    gap: 20px 48px;
    align-content: start;
    min-height: 0;
    padding: 14px 20px 20px;
    overflow: auto;
  }

  section {
    flex: 1 1 280px;
  }

  h3 {
    margin-block-end: 8px;
  }

  select {
    width: 100%;
  }

  p {
    margin-block-start: 6px;
    color: var(--quiet);
  }

  .one {
    display: flex;
    gap: 10px;
    align-items: baseline;
    padding-block: 4px;
  }

  .one input {
    flex: none;
    translate: 0 2px;
  }

  small {
    display: block;
    color: var(--quiet);
    font-size: var(--small);
    line-height: 18px;
  }

  .strength {
    display: flex;
    gap: 12px;
    align-items: center;
    margin-block-start: 8px;
  }

  .strength input {
    flex: 1;
    accent-color: var(--ink);
  }
</style>
