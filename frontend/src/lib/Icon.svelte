<script lang="ts">
  const PATHS = {
    back: 'M11 4 6 9l5 5',
    forward: 'm7 4 5 5-5 5',
    reload: 'M14.5 9a5.5 5.5 0 1 1-1.7-4M13 2v3.2H9.8',
    stop: 'm5 5 8 8M13 5l-8 8',
  }

  const { name }: { name: keyof typeof PATHS } = $props()
</script>

<svg aria-hidden="true" width="18" height="18" viewBox="0 0 18 18" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">
  <path d={PATHS[name]} />
</svg>
