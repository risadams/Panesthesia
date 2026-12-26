import type { Pane } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
import { LANGUAGES, PLACES } from './where'

export const AGENTS: Record<string, string> = { '': 'Chrome or Edge, as installed', iphone: 'Safari on an iPhone', safari: 'Safari on an iPad or a Mac', android: 'Chrome on Android' }
export const NETWORK: Record<string, string> = { '': "This computer's", fair: '4G', slow: 'Poor 4G', slower: '3G', none: 'None' }

export const WISHES = [
  { key: 'forced', name: 'As with a contrast theme' },
  { key: 'opaque', name: 'Nothing seen through' },
  { key: 'saving', name: 'Less data' },
  { key: 'print', name: 'Laid out for print' },
] as const

const list = (parts: (string | number | boolean | undefined)[], none: string) => {
  const text = parts.filter(Boolean).join(', ').toLowerCase()
  return text ? text[0].toUpperCase() + text.slice(1) : none
}
const named = (parts: (string | number | boolean | undefined)[], none: string) => parts.filter(Boolean).join(', ') || none

/** What is set in each group of a pane's settings, for when it is folded. */
export const told = {
  asks: (pane: Pane) =>
    list(
      [
        pane.scheme && `${pane.scheme} colours`,
        pane.motion && (pane.motion === 'reduce' ? 'less motion' : 'motion not reduced'),
        pane.contrast && `${pane.contrast} contrast`,
        ...WISHES.map(({ key, name }) => pane[key] && name),
      ],
      'As this computer',
    ),
  where: ({ language, rtl, zone, place }: Pane) =>
    named([language && (LANGUAGES.find(({ code }) => code === language)?.name ?? language), rtl && 'right to left', zone, place && (PLACES.find(({ at }) => at === place)?.name ?? place)], 'As this computer'),
  browser: ({ agent, network, slowed }: Pane) =>
    named([agent ? (AGENTS[agent] ?? agent) : 'As installed', network && (network === 'none' ? 'no network' : NETWORK[network]), (slowed ?? 0) > 1 && `${slowed}× slower`], ''),
  phone: ({ notch, strip, bars, keys, installed }: Pane) => list([notch && 'a notch', strip && 'a strip', bars && 'bars', keys && 'a keyboard', installed && 'an installed app'], 'Nothing'),
  own: ({ own, stays, session }: Pane) => named([own && (stays ? `Stays at ${own}` : own), session && `signed in as ${session}`], 'As the others'),
}
