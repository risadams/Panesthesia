/** Whether something has every word that was typed, in any order and anywhere in it. */
export function has(typed: string, ...texts: string[]): boolean {
  const all = texts.join('\n').toLowerCase()
  return typed.toLowerCase().split(/\s+/).every((word) => all.includes(word))
}

/** What a request is for, by what the browser calls it. The rest is "Other". */
export const KINDS: Record<string, string[]> = {
  Pages: ['Document'],
  Scripts: ['Script'],
  Styles: ['Stylesheet'],
  Pictures: ['Image'],
  Fonts: ['Font'],
  'Sound and video': ['Media', 'TextTrack'],
  Data: ['Fetch', 'XHR', 'EventSource', 'WebSocket', 'Preflight', 'Ping'],
}

export const kindOf = (kind: string) => Object.keys(KINDS).find((name) => KINDS[name].includes(kind)) ?? 'Other'
