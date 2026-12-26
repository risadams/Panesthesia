import type { Checked, Walked } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
import { faults, type Fault } from './check'
import { plainAddress } from './report'

/** A page of the site that something is wrong with, and in panes of which widths. */
export interface OnPage {
  address: string
  widths: number[]
}

/** One thing that is wrong, on however many pages. */
export type SiteFault = Omit<Fault, 'places' | 'link'> & { pages: OnPage[] }

const inOrder = (all: number[]) => [...new Set(all)].sort((one, other) => one - other)

/** What was found on every page, with what is alike put together. What is on the most pages comes first of its sort. */
export function siteFaults(walked: Walked[], widthOf: (pane: number) => number): SiteFault[] {
  const found = new Map<string, SiteFault>()
  for (const { address, found: checked } of walked) {
    for (const { places, ...rest } of faults((checked ?? []) as Checked[])) {
      const one = found.get(rest.key) ?? { ...rest, pages: [] }
      found.set(rest.key, one)
      one.pages.push({ address, widths: inOrder(places.map(({ pane }) => widthOf(pane))) })
    }
  }
  return [...found.values()].sort((one, other) => Number(other.bad) - Number(one.bad) || other.pages.length - one.pages.length)
}

const many = (count: number, one: string, more: string) => `${count} ${count === 1 ? one : more}`

const PROBLEMS: Record<string, (one: Walked) => string> = {
  status: ({ status }) => `answered ${status}`,
  elsewhere: () => 'leads to another site',
  file: () => "is a file, and not a page",
  unreachable: () => "couldn't be opened",
}

/** Why a page wasn't looked at, or nothing if it was. */
export const whyNot = (one: Walked) => (one.problem ? (PROBLEMS[one.problem]?.(one) ?? "didn't answer in time") : '')

/** How the walk came to its end, in whole sentences. */
export function howItEnded({ why, refused, left }: Walked, looked: number): string[] {
  if (why === 'sitemap') return ["The site has no sitemap that can be read. Follow its links instead, or write a list."]
  return [
    `${why === 'stopped' ? 'Stopped' : 'Done'} after ${many(looked, 'page', 'pages')}.`,
    ...(left > 0 ? [`${many(left, 'more is', 'more are')} known. Let it look at more pages to reach ${left === 1 ? 'it' : 'them'}.`] : []),
    ...(refused > 0 ? [`${many(refused, 'page was', 'pages were')} left alone, because the site's robots.txt asks for that. Write a list to look at ${refused === 1 ? 'it' : 'them'} anyway.`] : []),
  ]
}

/** The path of a page, which says enough within a site. What follows a ? stays, as it can be another page. */
export function pathOf(address: string): string {
  try {
    const { pathname, search } = new URL(address)
    return pathname + search
  } catch {
    return address
  }
}

const code = (text: string) => `\`${text.replaceAll('`', "'").replace(/\s+/g, ' ').trim()}\``

/** All of it as Markdown. */
export function siteAsMarkdown(found: SiteFault[], walked: Walked[], from: string): string {
  const looked = walked.filter(({ problem }) => !problem)
  const not = walked.filter(({ problem }) => problem)
  let site = from
  try {
    site = new URL(from).origin
  } catch {
    // Then it is said as it is.
  }
  return [
    '# What needs a look on the whole site',
    '',
    `- Site: <${plainAddress(site)}>`,
    `- Looked at: ${many(looked.length, 'page', 'pages')}`,
    '',
    ...(found.length === 0 ? ["Nothing was found. That doesn't mean that nothing is wrong.", ''] : []),
    ...found.flatMap(({ about, name, text, bad, pages }) => [
      `## ${about}`,
      '',
      `- Element: ${code(name)}`,
      ...(text ? [`- Its words: ${code(text)}`] : []),
      ...(bad ? [] : ['- Only worth a look']),
      `- On ${many(pages.length, 'page', 'pages')}:`,
      ...pages.map(({ address, widths }) => `  - <${plainAddress(address)}> at ${widths.join(', ')}`),
      '',
    ]),
    ...(not.length > 0 ? ["## Pages that weren't looked at", '', ...not.map((one) => `- <${plainAddress(one.address)}> ${whyNot(one)}`), ''] : []),
  ].join('\n')
}
