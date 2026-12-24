import type { Found, Head } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
import { bytes } from './network'

/** What was typed in the bench in place of the page's own words. */
export interface Words {
  title: string
  description: string
}

/** What search results have room for, roughly. They go by width, so there is no exact number. */
export const ROOM = { title: 60, description: 160 }

export const said = (head: Head, name: string) => head.metas?.find((meta) => meta.name === name)?.content ?? ''

/** The words that a link shows: its own if it has them, or else the page's. */
export function own(head: Head): Words {
  return { title: said(head, 'og:title') || said(head, 'twitter:title') || head.title, description: said(head, 'og:description') || said(head, 'twitter:description') || said(head, 'description') }
}

/** The words that one place takes, of those that the page has. */
export function wordsIn({ name }: Place, head: Head): Words {
  const usual = own(head)
  if (name === 'Google') return { title: head.title, description: said(head, 'description') }
  if (name === 'X') return { title: said(head, 'twitter:title') || usual.title, description: said(head, 'twitter:description') || usual.description }
  return usual
}

export interface Row {
  tag: string
  /** What the page has, or nothing. */
  value: string
  /** What there is to know about it. */
  note?: string
  /** Whether that is a fault, and not only something to know. */
  wrong?: boolean
}

const whole = (address: string) => /^https?:\/\//i.test(address)

function picture(head: Head, found: Found | undefined): Row {
  const value = said(head, 'og:image') || said(head, 'twitter:image')
  const row = { tag: 'og:image', value }
  if (!value) return { ...row, note: 'Links show no picture', wrong: true }
  if (!found) return { ...row, note: 'Looking' }
  const { problem, status, width, height, size } = found.picture
  if (problem === 'large') return { ...row, note: 'Over 10 MB, which is too large to be shown', wrong: true }
  if (problem === 'unreadable') return { ...row, note: "It isn't a picture that can be read. SVG isn't shown either", wrong: true }
  if (problem) return { ...row, note: status ? `The server answers ${status}` : "It can't be reached", wrong: true }
  const about = `${width} × ${height}, ${bytes(size)}`
  if (!whole(value)) return { ...row, note: `${about}. Its address has to start with https:// for others to find it`, wrong: true }
  if (width < 600 || height < 315) return { ...row, note: `${about}. Under 600 × 315 it's shown small, or not at all`, wrong: true }
  return { ...row, note: about }
}

function robots(head: Head, found: Found | undefined): Row {
  const value = said(head, 'robots')
  if (value.split(',').some((one) => ['noindex', 'none'].includes(one.trim().toLowerCase()))) return { tag: 'robots', value, note: 'Asks search engines to leave this page out', wrong: true }
  const NOTES: Record<string, string> = {
    open: 'robots.txt lets this page be found',
    closed: 'robots.txt closes this page off',
    none: 'There is no robots.txt, so nothing is closed off',
    unknown: "robots.txt can't be read",
  }
  return { tag: 'robots', value, note: found ? (NOTES[found.robots] ?? '') : 'Looking', wrong: found?.robots === 'closed' }
}

/** What the page has of all that a link needs, and what is wrong with it. */
export function rows(head: Head, found: Found | undefined): Row[] {
  const description = said(head, 'description')
  const canonical = { tag: 'canonical', value: head.canonical }
  const alt = said(head, 'og:image:alt') || said(head, 'twitter:image:alt')
  const card = said(head, 'twitter:card')
  const long = (text: string, room: number) => (text.length > room ? { note: `${text.length} characters. Search results may cut it off` } : {})
  return [
    head.title ? { tag: 'title', value: head.title, ...long(head.title, ROOM.title) } : { tag: 'title', value: '', note: 'The page has no title', wrong: true },
    description ? { tag: 'description', value: description, ...long(description, ROOM.description) } : { tag: 'description', value: '', note: 'Search results pick words from the page', wrong: true },
    { tag: 'og:title', value: said(head, 'og:title'), ...(said(head, 'og:title') ? {} : { note: 'The title is used' }) },
    { tag: 'og:description', value: said(head, 'og:description'), ...(said(head, 'og:description') ? {} : { note: description ? 'The description is used' : 'Links show none', wrong: !description }) },
    picture(head, found),
    ...(said(head, 'og:image') || said(head, 'twitter:image') ? [alt ? { tag: 'og:image:alt', value: alt } : { tag: 'og:image:alt', value: '', note: "The picture isn't described to those who can't see it", wrong: true }] : []),
    { tag: 'twitter:card', value: card, ...(card ? {} : { note: 'X may show the picture small' }) },
    !head.canonical ? { ...canonical, note: 'Copies of this page may be listed apart' } : whole(head.canonical) ? canonical : { ...canonical, note: 'Better with the whole address' },
    head.lang ? { tag: 'lang', value: head.lang } : { tag: 'lang', value: '', note: 'Screen readers guess the language', wrong: true },
    robots(head, found),
  ]
}

const quoted = (text: string) => text.replaceAll('&', '&amp;').replaceAll('"', '&quot;').replaceAll('<', '&lt;').replaceAll('>', '&gt;')

/** The tags that the page lacks, or that say something else than was typed, to be put in its head. */
export function toAdd(head: Head, words: Words): string {
  const lines: string[] = []
  const add = (kind: 'name' | 'property', name: string, content: string) => lines.push(`<meta ${kind}="${name}" content="${quoted(content)}">`)
  const before = own(head)
  const title = words.title.trim()
  const description = words.description.trim()
  const typed = { title: title !== before.title, description: description !== before.description }
  if (title && title !== head.title && (typed.title || !head.title)) lines.push(`<title>${quoted(title)}</title>`)
  if (description && description !== said(head, 'description') && (typed.description || !said(head, 'description'))) add('name', 'description', description)
  if (title && (!said(head, 'og:title') || typed.title)) add('property', 'og:title', title)
  if (description && (!said(head, 'og:description') || typed.description)) add('property', 'og:description', description)
  const wanted = said(head, 'og:image') || said(head, 'twitter:image')
  if (head.picture && (!said(head, 'og:image') || !whole(wanted))) add('property', 'og:image', head.picture)
  if (wanted && !said(head, 'og:image:alt') && !said(head, 'twitter:image:alt')) add('property', 'og:image:alt', 'Say what the picture shows')
  if (wanted && !said(head, 'twitter:card')) add('name', 'twitter:card', 'summary_large_image')
  // X has its own words, and they come before the others'.
  if (said(head, 'twitter:title') && title && said(head, 'twitter:title') !== title) add('name', 'twitter:title', title)
  if (said(head, 'twitter:description') && description && said(head, 'twitter:description') !== description) add('name', 'twitter:description', description)
  return lines.join('\n')
}

/** How one place shows a link, as far as is known. */
export interface Place {
  name: string
  picture: 'none' | 'above' | 'below' | 'beside'
  title: boolean
  description: boolean
  /** Whether the site's address comes first, and not last. */
  siteFirst: boolean
}

const place = (name: string, picture: Place['picture'], { title = true, description = true, siteFirst = true } = {}): Place => ({ name, picture, title, description, siteFirst })

export const PLACES: Place[] = [
  place('Google', 'none'),
  place('X', 'above', { description: false, siteFirst: false }),
  place('Facebook', 'above'),
  place('LinkedIn', 'beside', { description: false, siteFirst: false }),
  place('Slack', 'below'),
  place('Discord', 'below'),
  place('WhatsApp', 'beside', { siteFirst: false }),
  place('Bluesky', 'above', { siteFirst: false }),
]
