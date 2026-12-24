<!-- What a page waits for an answer to. The words may be the page's, so it always says whose they are. -->
<script lang="ts">
  import type { Answer, Question, Sample } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
  import { reason } from './reason'
  import Samples from './Samples.svelte'

  interface Props {
    question: Question
    /** Gives it. It fails if there is no such sample, and then it is asked still. */
    answer: (answer: Answer) => Promise<void>
  }

  const { question, answer }: Props = $props()

  // Once it is answered, the next may be a moment away.
  const { kind, site, message, value, again, files } = $derived(question)
  const who = $derived(site || 'This page')
  const words = $derived(
    {
      alert: { title: `${who} says`, yes: 'OK', no: '' },
      confirm: { title: `${who} asks`, yes: 'OK', no: 'Cancel' },
      prompt: { title: `${who} asks`, yes: 'OK', no: 'Cancel' },
      leave: { title: `Leave ${who}?`, yes: 'Leave', no: 'Stay' },
      files: { title: files?.drop ? `Drop a sample on ${who}` : `${who} asks for ${files?.folder ? 'a folder' : files?.several ? 'files' : 'a file'}`, yes: files?.drop ? 'Drop it' : 'Give it', no: 'Cancel' },
      'sign-in': { title: `Sign in to ${who}`, yes: 'Sign in', no: 'Cancel' },
    }[kind] ?? { title: `${who} asks`, yes: 'OK', no: 'Cancel' },
  )

  // svelte-ignore state_referenced_locally
  let text = $state(kind === 'prompt' ? value : '')
  let password = $state('')
  // svelte-ignore state_referenced_locally
  let sample = $state.raw<Sample>({ kind: 'right', ending: files?.types?.[0]?.ending ?? '', size: 0 })
  let failed = $state('')
  let answered = $state(false)

  async function reply(ok: boolean) {
    if (answered) return
    answered = true
    failed = ''
    try {
      await answer(ok ? { ok, text, password, ...(files && { sample }) } : { ok, text: '', password: '' })
    } catch (error) {
      failed = reason(error)
      answered = false
    }
  }

  function show(dialog: HTMLDialogElement) {
    const before = document.activeElement
    dialog.showModal()
    // It is taken away rather than closed, and then nothing gives focus back.
    return () => void (before instanceof HTMLElement && setTimeout(() => before.focus({ preventScroll: true })))
  }

  function submit(event: SubmitEvent) {
    event.preventDefault()
    void reply(true)
  }

  // Escape is no, but an alert has only the one answer.
  function cancel(event: Event) {
    event.preventDefault()
    void reply(kind === 'alert')
  }
</script>

<dialog {@attach show} oncancel={cancel} aria-labelledby="question">
  <form onsubmit={submit}>
    <h2 id="question">{words.title}</h2>
    {#if kind === 'leave'}
      <p>What you changed may not be saved.</p>
    {:else if kind === 'sign-in'}
      {#if message}<p>It calls itself “{message}”.</p>{/if}
      {#if again}<p role="alert">That name or password wasn't right.</p>{/if}
      <!-- svelte-ignore a11y_autofocus -->
      <label>Name <input bind:value={text} autocomplete="off" spellcheck="false" autocapitalize="off" autofocus /></label>
      <label>Password <input type="password" bind:value={password} autocomplete="off" /></label>
    {:else if files}
      <Samples wants={files} bind:sample />
      {#if failed}<p role="alert">{failed}</p>{/if}
    {:else}
      <p class="page">{message}</p>
      {#if kind === 'prompt'}
        <!-- svelte-ignore a11y_autofocus -->
        <input aria-label="Answer" bind:value={text} autocomplete="off" autofocus />
      {/if}
    {/if}
    {#if question.panes && question.panes.length > 1}<small>Asked in {question.panes.length} panes. Your answer is for all of them.</small>{/if}
    <footer>
      {#if words.no}<button type="button" onclick={() => reply(false)}>{words.no}</button>{/if}
      <!-- svelte-ignore a11y_autofocus -->
      <button class="main" disabled={answered && kind === 'files'} autofocus={kind !== 'prompt' && kind !== 'sign-in'}>{words.yes}</button>
    </footer>
  </form>
</dialog>

<style>
  dialog {
    box-sizing: border-box;
    width: min(28rem, 90vw);
    padding: 20px;
    border: 1px solid var(--edge);
    border-radius: 4px;
    background: var(--paper);
    color: var(--ink);
  }

  dialog::backdrop {
    background: rgb(26 22 20 / 45%);
  }

  form {
    display: grid;
    gap: 14px;
  }

  .page {
    max-height: 40vh;
    overflow: auto;
    white-space: pre-wrap;
  }

  label {
    display: grid;
    grid-template-columns: 6rem 1fr;
    align-items: center;
  }

  footer {
    display: flex;
    justify-content: flex-end;
    gap: 8px;
  }
</style>
