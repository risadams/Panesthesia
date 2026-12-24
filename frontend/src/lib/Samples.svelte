<!-- What to give a page that asks for files. It never gets one of the user's. -->
<script module lang="ts">
  let size = 20 // How large the last large one was, in megabytes.
</script>

<script lang="ts">
  import type { Sample, Wants } from '../../bindings/github.com/risadams/panesthesia/internal/panes'

  interface Props {
    wants: Wants
    sample: Sample
  }

  let { wants, sample = $bindable() }: Props = $props()

  const types = $derived(wants.types ?? [])
  let ending = $state(sample.ending)
  let kind = $state('right')
  let megabytes = $state<number | undefined>(size)

  const type = $derived(types.find((one) => one.ending === ending))
  const kinds = $derived([
    { kind: 'right', name: 'One that is fine', about: `sample.${ending}` },
    ...(wants.several || wants.drop ? [{ kind: 'several', name: 'Three at once', about: 'Of other types too, if it takes them' }] : []),
    ...(wants.wrong ? [{ kind: 'wrong', name: "One of a type it doesn't take", about: `sample.${wants.wrong}` }] : []),
    { kind: 'empty', name: 'An empty one', about: 'With nothing in it' },
    { kind: 'large', name: 'A large one', about: '' },
    { kind: 'awkward', name: 'One with an awkward name', about: 'Long, with accents' },
  ])

  $effect(() => {
    if (megabytes) size = megabytes
    sample = { kind, ending, size: megabytes ?? 0 }
  })
</script>

<p>It gets a sample that is made for this, and never a file of yours.{wants.folder ? ' It comes in a folder, with two others.' : ''}</p>
{#if types.length > 1}
  <label class="type">
    Type
    <select bind:value={ending}>
      {#each types as { ending, name } (ending)}<option value={ending}>{name} (.{ending})</option>{/each}
    </select>
  </label>
{/if}
{#if type && !type.real}<p class="quiet">Only the name of a .{ending} sample is right. What is in it is plain text.</p>{/if}
<fieldset>
  <legend>Sample</legend>
  {#each kinds as one (one.kind)}
    <div>
      <label><input type="radio" name="sample" value={one.kind} bind:group={kind} />{one.name}</label>
      {#if one.kind === 'large'}
        <span><input type="number" aria-label="Megabytes" min="1" max="500" step="1" required={kind === 'large'} bind:value={megabytes} onfocus={() => (kind = 'large')} /> MB</span>
      {:else}
        <small>{one.about}</small>
      {/if}
    </div>
  {/each}
</fieldset>

<style>
  p {
    margin: 0;
  }

  .quiet,
  small {
    color: var(--quiet);
  }

  .type {
    display: grid;
    grid-template-columns: 6rem 1fr;
    align-items: center;
  }

  fieldset {
    display: grid;
    gap: 6px;
    margin: 0;
    padding: 0;
    border: 0;
  }

  legend {
    padding: 0 0 6px;
  }

  div {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 2px 12px;
    min-height: 28px;
  }

  div label {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  input[type='number'] {
    width: 5rem;
  }
</style>
