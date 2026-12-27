<!-- A script, with its parts told apart by colour. It is all on one line, because it lies under what is typed. -->
<script lang="ts">
  import { tokens } from './script'

  const { text }: { text: string } = $props()
</script>

{#each tokens(text) as token (token.at)}{#if token.kind === 'space' || token.kind === 'name' || token.kind === 'mark'}{token.text}{:else}<span class="token {token.kind}">{token.text}</span>{/if}{/each}

<style>
  .text,
  .pattern {
    color: var(--good);
  }

  .number {
    color: var(--still);
    font: inherit;
  }

  .word {
    color: var(--named);
  }

  .comment {
    color: var(--quiet);
  }
</style>
