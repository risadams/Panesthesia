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
      certificate: { title: `Trust ${who}?`, yes: 'Trust it', no: "Don't" },
      'sign-in': { title: `Sign in to ${who}`, yes: 'Sign in', no: 'Cancel' },
    }[kind] ?? { title: `${who} asks`, yes: 'OK', no: 'Cancel' },
  )

  const doubt = $derived(
    {
      ERR_CERT_AUTHORITY_INVALID: "This computer doesn't trust its certificate, as is usual for one that was made for testing.",
      ERR_CERT_COMMON_NAME_INVALID: 'Its certificate was made for another address.',
      ERR_CERT_DATE_INVALID: "Its certificate has run out, or isn't valid yet.",
    }[message] ?? `Something is wrong with its certificate (${message}).`,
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
    {:else if kind === 'certificate'}
      <p>{doubt}</p>
      <p>It is on this computer or on your own network. Trust it only if you know what runs there.</p>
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
      <!-- svelte-ignore a11y_autofocus -->
      {#if words.no}<button type="button" autofocus={kind === 'certificate'} onclick={() => reply(false)}>{words.no}</button>{/if}
      <!-- svelte-ignore a11y_autofocus -->
      <button class:main={kind !== 'certificate'} disabled={answered && kind === 'files'} autofocus={!['prompt', 'sign-in', 'certificate'].includes(kind)}>{words.yes}</button>
    </footer>
  </form>
</dialog>

<style>
  dialog {
    box-sizing: border-box;
    width: min(28rem, 90vw);
    padding: 20px;
    border: var(--stroke) solid var(--edge);
    border-radius: var(--corner);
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
