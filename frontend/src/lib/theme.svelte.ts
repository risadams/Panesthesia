import { MediaQuery } from 'svelte/reactivity'

// It follows the system until it is switched here, and then stays as it was switched.
const KEPT = 'theme'
const system = new MediaQuery('prefers-color-scheme: dark')
let chosen = $state(localStorage.getItem(KEPT))

/** Whether the window is dark. The pages in the panes have their own setting for that. */
export const isDark = () => (chosen ? chosen === 'dark' : system.current)

export function flipTheme() {
  chosen = isDark() ? 'light' : 'dark'
  localStorage.setItem(KEPT, chosen)
  show()
}

function show() {
  if (chosen) document.documentElement.dataset.theme = chosen
}
show()
