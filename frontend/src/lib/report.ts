import type { Fault } from './check'

/** Where each pane is, and how wide, for what is written about them. */
export interface Seen {
  pane: number
  width: number
  address: string
}

/** An address without what may be secret in it: who is signed in, and what follows a ?. A # is only kept if it is part of the way there. */
export function plainAddress(address: string): string {
  const [page, part = ''] = address.replace(/^(\w+:\/\/)[^/?#]*@/, '$1').split(/#(.*)/s)
  return page.split('?')[0] + (/^!?\//.test(part) ? `#${part.split('?')[0]}` : '')
}

/** Something of the page's, so that nothing in it is taken for Markdown. */
const code = (text: string) => `\`${text.replaceAll('`', "'").replace(/\s+/g, ' ').trim()}\``

const inOrder = (all: number[]) => [...new Set(all)].sort((one, other) => one - other)

/** The addresses of some panes, with their widths if there are several. */
function pages(all: Seen[]): string[] {
  const at = new Map<string, number[]>()
  for (const { address, width } of all) if (address) at.set(plainAddress(address), [...(at.get(plainAddress(address)) ?? []), width])
  return [...at].map(([address, widths]) => `- Page: <${address}>${at.size > 1 ? ` at ${inOrder(widths).join(', ')}` : ''}`)
}

function lines(fault: Fault, seen: Seen[]): string[] {
  const { name, text, bad, link, places } = fault
  const times = Math.max(...places.map(({ layers }) => layers.length))
  const widths = inOrder(seen.filter(({ pane }) => places.some((place) => place.pane === pane)).map(({ width }) => width))
  return [
    `- Element: ${code(name)}${times > 1 ? `, ${times} times` : ''}`,
    ...(text ? [`- Its words: ${code(text)}`] : []),
    ...(link ? [`- Leads to: ${code(plainAddress(link.address))}`] : []),
    `- Widths: ${widths.join(', ')}`,
    ...(bad ? [] : ['- Only worth a look']),
  ]
}

const sentence = ({ about, link }: Fault) => link?.about ?? about

/** One fault as Markdown, with where it is. */
export function oneAsMarkdown(fault: Fault, seen: Seen[]): string {
  const there = seen.filter(({ pane }) => fault.places.some((place) => place.pane === pane))
  return [`**${sentence(fault)}**`, '', ...lines(fault, seen), ...pages(there), ''].join('\n')
}

/** All of them as Markdown, with what couldn't be told. */
export function allAsMarkdown(faults: Fault[], unknown: string[], seen: Seen[]): string {
  return [
    '# What needs a look',
    '',
    ...pages(seen),
    `- Looked at: ${inOrder(seen.map(({ width }) => width)).join(', ')} wide`,
    '',
    ...(faults.length === 0 ? ["Nothing was found. That doesn't mean that nothing is wrong.", ''] : []),
    ...faults.flatMap((fault) => [`## ${sentence(fault)}`, '', ...lines(fault, seen), '']),
    ...(unknown.length > 0 ? ["## What couldn't be told", '', ...unknown.map((line) => `- ${line}`), ''] : []),
  ].join('\n')
}
