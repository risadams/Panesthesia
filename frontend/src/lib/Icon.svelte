<script lang="ts">
  const PATHS = {
    back: 'M15 5l-7 7 7 7',
    forward: 'M9 5l7 7-7 7',
    reload: 'M19 12a7 7 0 1 1-2.2-5.1M19 3v4.5h-4.5',
    stop: 'M6 6l12 12M18 6L6 18',
    close: 'M6 6l12 12M18 6L6 18',
    fold: 'M5 9l7 7 7-7',
    right: 'M4 5h16v14H4zM14 5v14',
    bottom: 'M4 5h16v14H4zM4 14h16',
    outside: 'M13 5h6v6M19 5l-8 8M17 14v5H5V7h5',
    file: 'M12 4v10M8 10l4 4 4-4M5 16v4h14v-4',
    plus: 'M12 5v14M5 12h14',
    minus: 'M5 12h14',
    focus: 'M4 9V4h5M15 4h5v5M20 15v5h-5M9 20H4v-5',
    move: 'M12 3v18M3 12h18M9 6l3-3 3 3M9 18l3 3 3-3M6 9l-3 3 3 3M18 9l3 3-3 3',
    night: 'M20 14.5A8.5 8.5 0 0 1 9.5 4a8.5 8.5 0 1 0 10.5 10.5z',
    settings: 'M4 7h10M18 7h2M4 17h2M10 17h10M16 4.5a2.5 2.5 0 1 0 0 5 2.5 2.5 0 0 0 0-5zM8 14.5a2.5 2.5 0 1 0 0 5 2.5 2.5 0 0 0 0-5z',
    panes: 'M3 5h18v14H3zM8 5v14M16 5v14',
    build: 'M4 20l9.5-9.5M14 4l6 6-3 3-6-6zM4 20l1-4',
    pick: 'M11 19H5V5h14v6M12 12l8 3-3.5 1.5L15 20z',
    drop: 'M12 3.5l5.2 6.3a7 7 0 1 1-10.4 0z',
    debug: 'M4 5h16v14H4zM8 10l3 2.5L8 15M13 15h3',
    devtools: 'M8 6l-6 6 6 6M16 6l6 6-6 6M14 4l-4 16',
    check: 'M4 12.5l5 5L20 6.5',
    compare: 'M4 4h11v11H4zM9 9h11v11H9z',
    share: 'M7 12l10-6M7 12l10 6M7 9.5a2.5 2.5 0 1 0 0 5 2.5 2.5 0 0 0 0-5zM18 3.5a2.5 2.5 0 1 0 0 5 2.5 2.5 0 0 0 0-5zM18 15.5a2.5 2.5 0 1 0 0 5 2.5 2.5 0 0 0 0-5z',
    above: 'M12 20V9M7 13l5-5 5 5M5 4h14',
    bare: 'M4 9V5h4M16 5h4v4M20 15v4h-4M8 19H4v-4M9 9h6v6H9z',
    agent: 'M4 5h16v11H11l-5 4v-4H4zM9 10.5h.01M15 10.5h.01',
  }

  const { name, size = 18 }: { name: keyof typeof PATHS; size?: number } = $props()
</script>

<svg
  aria-hidden="true"
  width={size}
  height={size}
  viewBox="0 0 24 24"
  fill="none"
  stroke="currentColor"
  stroke-width={size > 20 ? 1.7 : 2}
  stroke-linecap="round"
  stroke-linejoin="round"
>
  <path d={PATHS[name]} />
</svg>
