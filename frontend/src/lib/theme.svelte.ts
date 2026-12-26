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

/** The themes of the window, which Git Revenge has too. style.css has what each looks like, and Ink
 *  is what it has without one. The swatches are of its paper, its accent and what holds still. */
export const LOOKS = [
  { id: 'ink', name: 'Ink', about: 'Watercolour ink on paper. The default.', font: 'Fraunces Variable', swatch: ['#faf6ef', '#cb0162', '#1a5b6e'] },
  { id: 'corporate', name: 'Corporate', about: 'Slate and steel blue. Quiet enough for work.', font: 'Inter Variable', swatch: ['#f6f7f9', '#2c5a85', '#3a6762'] },
  { id: 'phosphor', name: 'Phosphor', about: "A terminal's green, with square corners.", font: 'JetBrains Mono Variable', swatch: ['#0c100d', '#5ee08a', '#e6b450'] },
  { id: 'contrast', name: 'High Contrast', about: 'Black and white, at 7:1 or more.', font: 'Atkinson Hyperlegible Next Variable', swatch: ['#ffffff', '#0b3ea8', '#000000'] },
] as const
export type Look = (typeof LOOKS)[number]['id']

const KEPT_LOOK = 'look'
let worn = $state<Look>(LOOKS.find(({ id }) => id === localStorage.getItem(KEPT_LOOK))?.id ?? 'ink')
export const look = () => worn

export function useLook(wanted: Look) {
  worn = wanted
  localStorage.setItem(KEPT_LOOK, wanted)
  show()
}

function show() {
  if (chosen) document.documentElement.dataset.theme = chosen
  else delete document.documentElement.dataset.theme
  if (worn !== 'ink') document.documentElement.dataset.uiTheme = worn
  else delete document.documentElement.dataset.uiTheme
}
show()
