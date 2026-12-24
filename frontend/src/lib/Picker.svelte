<!--
  What the browser would open outside a page, opened by the window instead: the options of a
  drop-down, a calendar, a clock or the colours. It is a field of the window's own, laid over the
  page's and never seen, so what opens looks and works as it does in any other app.
-->
<script lang="ts">
  import type { Ask } from '../../bindings/github.com/risadams/panesthesia/internal/panes'

  interface Props {
    ask: Ask
    zoom: number
    /** Whether a button is still held on the pane. A list opened under one might take its release. */
    held: boolean
    choose: (text: string) => void
    /** It has closed, with something chosen or not. */
    done: () => void
  }

  const { ask, zoom, held, choose, done }: Props = $props()

  let field: HTMLSelectElement | HTMLInputElement | undefined = $state()
  let opened = false
  // An engine that can't open it for us shows the field itself, to be pressed.
  let bare = $state(false)

  const groups = $derived.by(() => {
    const all: { name: string; options: { label: string; disabled: boolean; at: number }[] }[] = []
    for (const [at, { label, group, disabled, hidden }] of (ask.options ?? []).entries()) {
      if (hidden) continue
      if (all.at(-1)?.name !== group) all.push({ name: group, options: [] })
      all.at(-1)?.options.push({ label, disabled, at })
    }
    return all
  })

  function isOpen(element: Element) {
    try {
      return element.matches(':open')
    } catch {
      return undefined // The engine doesn't know the word.
    }
  }

  $effect(() => {
    if (!field || held || opened) return
    opened = true
    field.focus({ preventScroll: true })
    try {
      field.showPicker()
    } catch {
      bare = true
    }
    if (bare || isOpen(field) === undefined) return
    const element = field
    // Nothing says that it was closed without a choice. Someone quick may have closed it before the
    // first look, so one that isn't open for a while counts as closed too.
    let was = isOpen(element)
    let looks = 0
    const watch = setInterval(() => {
      const open = isOpen(element)
      if (!open && (was || ++looks > 10)) done()
      was ||= open
    }, 50)
    return () => clearInterval(watch)
  })

  function changed(event: Event) {
    choose((event.currentTarget as HTMLInputElement).value)
    if (ask.kind === 'select') done()
  }

  function key(event: KeyboardEvent) {
    if (event.key === 'Escape' || event.key === 'Tab') {
      event.preventDefault()
      done()
    }
  }

  const place = $derived(`left: ${ask.x * zoom}px; top: ${ask.y * zoom}px; width: ${ask.width * zoom}px; height: ${ask.height * zoom}px`)
</script>

{#if ask.kind === 'select'}
  <select bind:this={field} class:bare style={place} aria-label="Choose" value={String(ask.selected)} onchange={changed} onkeydown={key} onblur={done}>
    {#each groups as { name, options } (options[0].at)}
      {#if name}
        <optgroup label={name}>
          {#each options as { label, disabled, at } (at)}<option value={String(at)} {disabled}>{label}</option>{/each}
        </optgroup>
      {:else}
        {#each options as { label, disabled, at } (at)}<option value={String(at)} {disabled}>{label}</option>{/each}
      {/if}
    {/each}
  </select>
{:else}
  <input
    bind:this={field}
    class:bare
    style={place}
    type={ask.kind}
    aria-label="Choose"
    value={ask.value}
    min={ask.min || undefined}
    max={ask.max || undefined}
    step={ask.step || undefined}
    onchange={changed}
    onkeydown={key}
    onblur={done}
  />
{/if}

<style>
  select,
  input {
    position: absolute;
    min-width: 1px;
    padding: 0;
    opacity: 0;
    pointer-events: none;
  }

  .bare {
    opacity: 1;
    pointer-events: auto;
    min-width: 10rem;
    min-height: 1.75rem;
  }
</style>
