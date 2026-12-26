import { Window } from '@wailsio/runtime'
import { devicePixelRatio } from 'svelte/reactivity/window'

/** How large the app is drawn, in percent. The panes are drawn as large as the canvas's own zoom says. */
export const SIZES = [80, 90, 100, 110, 125, 150, 175, 200]
const USUAL = 100
const KEPT = 'size'

let chosen = $state(SIZES.find((one) => String(one) === localStorage.getItem(KEPT)) ?? USUAL)
export const size = () => chosen

// The web view does it, as a browser zooms a page. All that is laid out then has less room, and
// the panes are drawn again for the pixels they get.
const show = () => void Window.SetZoom(chosen / 100).catch(() => {})
if (chosen !== USUAL) show()

export function useSize(wanted: number) {
  if (wanted === chosen || !SIZES.includes(wanted)) return
  chosen = wanted
  localStorage.setItem(KEPT, String(wanted))
  show()
}
export const usualSize = () => useSize(USUAL)
/** The next size up or down, if there is one. */
export const sized = (up: boolean) => useSize(SIZES[SIZES.indexOf(chosen) + (up ? 1 : -1)])

// Chromium counts its zoom in the pixel ratio, and WebKit, on macOS and Linux, does not.
const counted = navigator.userAgent.includes('Chrome/')
/** How many of the screen's own pixels one of the window's is. */
export const density = () => (devicePixelRatio.current ?? 1) * (counted ? 1 : chosen / 100)
