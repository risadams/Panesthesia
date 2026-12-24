import { MediaQuery } from 'svelte/reactivity'

// It follows the system until it is switched here, and then stays as it was switched.
const KEPT = 'theme'
const system = new MediaQuery('prefers-color-scheme: dark')
let chosen = $state(localStorage.getItem(KEPT))

/** Whether the window is dark. The pages in the panes have their own setting for that. */
export const isDark = () => (chosen ? chosen === 'dark' : system.current)

/** Empty follows the system. */
export type Theme = '' | 'light' | 'dark'
export const theme = (): Theme => (chosen === 'light' || chosen === 'dark' ? chosen : '')

export function useTheme(wanted: Theme) {
  chosen = wanted || null
  if (wanted) localStorage.setItem(KEPT, wanted)
  else localStorage.removeItem(KEPT)
  show()
}

export const flipTheme = () => useTheme(isDark() ? 'light' : 'dark')

function show() {
  if (chosen) document.documentElement.dataset.theme = chosen
  else delete document.documentElement.dataset.theme
}
show()
