/** What the window's own keys do. Every other key goes to the page that is typed in. */
export type Shortcut = 'parts' | 'address' | 'find' | 'inspect' | 'back' | 'forward' | 'reload' | 'fresh' | 'options' | 'restore' | 'tools' | 'tab' | 'next' | 'previous' | 'larger' | 'smaller' | 'usual' | 'system'

export const onMac = () => navigator.platform.startsWith('Mac')

/**
 * What a key does to the window, if anything. "system" is for the system to deal with. Many sites
 * have a use of their own for Control with K or a comma, so those are the page's while the keys go
 * `toPage`.
 */
export function shortcut(event: KeyboardEvent, mac: boolean, toPage: boolean): Shortcut | undefined {
  const { altKey: alt, ctrlKey: control, metaKey: meta, shiftKey: shift } = event
  const key = event.key.toLowerCase()
  if (key === 'f6') return 'parts'
  if (key === 'tab' && control && !alt && !meta) return shift ? 'previous' : 'next'
  if (key === 'f5' && !alt && !meta) return control || shift ? 'fresh' : 'reload'
  if (mac ? meta && !control && !alt : control && !alt && !meta) {
    if (key === 'l' && !shift) return 'address'
    if (shift ? key === 'p' : key === 'k' && !toPage) return 'find'
    if (key === ',' && !shift && !toPage) return 'options'
    if (key === 'c' && shift) return 'inspect'
    if (key === 't') return shift ? 'restore' : 'tab'
    if (key === 'h' && shift) return 'tools'
    if (key === 'r') return shift ? 'fresh' : 'reload'
    if (key === '+' || key === '=') return 'larger' // A plus needs Shift on many keyboards.
    if (key === '-') return 'smaller'
    if (key === '0' && !shift) return 'usual'
  }
  if (mac) {
    if (!meta || control || alt) return undefined
    if (key === '[') return 'back'
    if (key === ']') return 'forward'
    return ['q', 'w', 'h', 'm', '`'].includes(key) ? 'system' : undefined
  }
  if (!alt || control || meta) return undefined
  if (key === 'arrowleft') return 'back'
  if (key === 'arrowright') return 'forward'
  return key === 'f4' ? 'system' : undefined
}
