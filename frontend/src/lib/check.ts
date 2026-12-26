import type { Checked, Finding, Followed, Leading, Link } from '../../bindings/github.com/risadams/panesthesia/internal/panes'

/** The ways to see the pages. The browser does some, by Go's names for them (internal/panes/sight.go), and the rest are drawn over the panes. */
export const SIGHTS: Record<string, { name: string; about: string; words: string; drawn?: boolean }> = {
  '': { name: 'As they are', about: '', words: 'normal reset' },
  red: { name: 'Without red', about: 'About 1 man in 100 sees like this', words: 'protanopia' },
  green: { name: 'Without green', about: 'About 1 man in 100 sees like this, and 5 more see green less well', words: 'deuteranopia' },
  blue: { name: 'Without blue', about: 'Very few people see like this', words: 'tritanopia' },
  grey: { name: 'Without colour', about: 'Very few people see like this. It also shows what only colour tells', words: 'achromatopsia greyscale grayscale' },
  blur: { name: 'Blurred', about: 'As without the glasses that someone needs', words: 'blurry low vision' },
  sun: { name: 'In bright sun', about: 'As on a phone outdoors', words: 'contrast washed out' },
  cataract: { name: 'With cataracts', about: 'Clouded, faded and a little yellow, as many older people see', words: 'cloudy blurry low vision', drawn: true },
  tunnel: { name: 'Through a tunnel', about: 'As glaucoma can leave it. The pointer is where they look', words: 'glaucoma peripheral field low vision', drawn: true },
  middle: { name: 'Without the middle', about: 'As macular degeneration can leave it. The pointer is where they look', words: 'macular degeneration central low vision', drawn: true },
  dim: { name: 'On a dim screen', about: 'As with the brightness turned down', words: 'dark brightness battery night', drawn: true },
}

/** What can be drawn over the pages, by Go's names for it (internal/panes/marks.go). */
export const MARKS: { kind: string; name: string; about: string }[] = [
  { kind: 'boxes', name: 'Boxes', about: 'Round every element' },
  { kind: 'faint', name: 'Faint text', about: 'With how far it stands out' },
  { kind: 'small', name: 'Small targets', about: 'In panes with a touch screen' },
  { kind: 'order', name: 'Order of Tab', about: 'Where Tab goes, one after the other' },
  { kind: 'headings', name: 'Headings', about: 'With their levels' },
  { kind: 'stacked', name: 'Stacking', about: 'What has a z-index or makes a stacking context' },
]

/** What the pages can be tried with, by Go's names for it (internal/panes/strain.go). */
export const STRAINS: { kind: string; name: string; about: string; words: string }[] = [
  { kind: 'longer', name: 'Longer words', about: 'A third longer, as a translation is', words: 'translate pseudo localisation i18n text expansion' },
  { kind: 'long', name: 'Words run together', about: 'Up to 30 letters without a space', words: 'long word unbroken overflow wrap german' },
  { kind: 'spacing', name: 'Wider spacing', about: 'What a page has to bear, by WCAG 1.4.12', words: 'text spacing line height letter accessibility' },
  { kind: 'letters', name: 'Larger letters', about: 'Twice as large, as set in the browser. A page that sets them in pixels stays as it is', words: 'font size text zoom rem accessibility' },
  { kind: 'scripts', name: 'No scripts', about: 'As when they fail to load', words: 'disable javascript js noscript off' },
  { kind: 'styles', name: 'No styles', about: 'Without its stylesheets', words: 'disable css naked off' },
  { kind: 'pictures', name: 'No pictures', about: 'What is left is what their alt says', words: 'disable images alt off' },
]

/** One thing that is wrong, and everywhere it is. */
export interface Fault {
  key: string
  kind: string
  name: string
  /** The words of the first of them, if it has any. */
  text: string
  bad: boolean
  about: string
  /** A colour that would do, as #rrggbb. */
  colour?: string
  /** Where it leads if it is a link, and what is wrong with it without saying where. */
  link?: { address: string; about: string }
  places: { pane: number; layers: number[] }[]
}

// The order they are listed in. What breaks a page comes first.
const KINDS = ['wide', 'faint', 'field', 'nameless', 'picture', 'role', 'aria', 'unfit', 'needs', 'lost', 'small', 'heading', 'empty', 'lang', 'main', 'order']

function aboutOf({ kind, a, b, bad, what = '' }: Finding): string {
  const [name, of] = what.split(' ')
  switch (kind) {
    case 'wide':
      return a > b ? `The page scrolls sideways. This is ${a} wide, and there is room for ${b}.` : `The page scrolls sideways. This is ${a} wide, and starts too far over.`
    case 'faint':
      return `The text is too faint: ${a}:1, and it needs ${b}:1.${what && ` The nearest colour that passes is ${what}.`}`
    case 'field':
      return "The field has no label, so a screen reader can't say what it is for."
    case 'nameless':
      return "It has no words, so a screen reader can't say what it does. Add an aria-label."
    case 'picture':
      return 'The picture says nothing to a screen reader. Add an alt, and leave it empty if the picture only decorates.'
    case 'small':
      return `${a} × ${b} is ${bad ? 'too ' : ''}small for a finger. 44 each way is comfortable.`
    case 'heading':
      return b ? `The headings go from h${b} to h${a}.` : `The first heading is an h${a}, not an h1.`
    case 'empty':
      return `The h${a} has no words in it.`
    case 'lang':
      return "The page doesn't say what language it is in. Add a lang to its html."
    case 'order':
      return `Tab comes here out of turn. Take away its tabindex of ${a}.`
    case 'role':
      return `There is no role called ${what}.`
    case 'aria':
      return `There is no attribute called ${what}.`
    case 'unfit':
      return of === 'generic' ? `${name} does nothing here, because the element has no role.` : `${name} does nothing for its role, which is ${of}.`
    case 'needs':
      return `Its role is ${of}, and that says nothing without ${name}.`
    case 'lost':
      return `Its ${name} leads to ${of}, and nothing ${bad ? '' : 'here now '}has that id.`
    case 'main':
      return a ? `The page has ${a} main parts, and nobody can tell which one it is about.` : 'The page has no main part to skip to. Put what it is about in a main.'
  }
  return ''
}

/** How much worse one is than another of its kind. Only some can be told apart so. */
const worse = (one: Finding, other: Finding) =>
  one.kind === 'faint' ? other.a - one.a : one.kind === 'small' ? Math.min(other.a, other.b) - Math.min(one.a, one.b) : one.kind === 'wide' ? one.a - one.b - (other.a - other.b) : 0

/** What was found in every pane, with what is alike put together. It is described by the worst of them. */
export function faults(all: Checked[]): Fault[] {
  const found = new Map<string, Fault & { worst: Finding }>()
  for (const { pane, findings } of all) {
    for (const finding of findings ?? []) {
      const { kind, name, text, bad, layer, a, b, what } = finding
      const key = [kind, name, bad, ...(/^(heading|empty)$/.test(kind) ? [a, b, text] : []), ...(kind === 'faint' ? [] : [what])].join('|')
      const fault = found.get(key) ?? { key, kind, name, text, bad, about: '', places: [], worst: finding }
      found.set(key, fault)
      if (worse(finding, fault.worst) > 0) Object.assign(fault, { worst: finding, text })
      const place = fault.places.find((one) => one.pane === pane)
      if (place) place.layers.push(layer)
      else fault.places.push({ pane, layers: [layer] })
    }
  }
  return [...found.values()]
    .map(({ worst, ...fault }) => ({ ...fault, about: aboutOf(worst), ...(worst.kind === 'faint' && /^#[0-9a-f]{6}$/.test(worst.what ?? '') ? { colour: worst.what } : {}) }))
    .sort((one, other) => Number(other.bad) - Number(one.bad) || KINDS.indexOf(one.kind) - KINDS.indexOf(other.kind))
}

/** Whether a link works, as far as its answer tells. Many sites turn away whoever isn't a person. */
export function verdict({ status, problem }: Followed): 'works' | 'broken' | 'unsure' {
  if (status >= 200 && status < 400) return 'works'
  if (status === 404 || status === 410 || (status >= 500 && status < 600)) return 'broken'
  return problem && problem !== 'slow' ? 'broken' : 'unsure'
}

/** An address without what goes without saying. */
export const brief = (address: string) => {
  const short = address.replace(/^https?:\/\/(www\.)?/, '').replace(/\/$/, '')
  return short.length > 70 ? `${short.slice(0, 69)}…` : short
}

const WHY: Record<string, string> = { nowhere: 'There is no site of that name', certificate: "The site's certificate isn't good" }
const NOTHING = 'Nothing answered'

function aboutLink({ address, problem }: Link, answer?: Followed): string {
  if (problem === 'part') return `The link leads to ${address.slice(address.indexOf('#'))}, and nothing on the page is called that.`
  if (problem) return `The link goes to ${brief(address)}, which isn't an address.`
  if (answer?.status) return `The link is broken. ${brief(address)} answered ${answer.status}.`
  return `The link is broken. ${WHY[answer?.problem ?? ''] ?? NOTHING}: ${brief(address)}.`
}

/** The same without the address, which may have something in it that isn't for everyone. */
function plainlyAboutLink({ problem }: Link, answer?: Followed): string {
  if (problem) return problem === 'part' ? "The link leads to a part of the page that isn't there." : "The link goes to what isn't an address."
  if (answer?.status) return `The link is broken. It answered ${answer.status}.`
  return `The link is broken. ${WHY[answer?.problem ?? ''] ?? NOTHING}.`
}

/** The links that don't work, as faults. Those that can be followed have to be first. */
export function brokenLinks(all: Leading[], answers: ReadonlyMap<string, Followed>): Fault[] {
  const found = new Map<string, Fault>()
  for (const { pane, links } of all) {
    for (const link of links ?? []) {
      const answer = answers.get(link.address)
      if (!link.problem && !(answer && verdict(answer) === 'broken')) continue
      const key = `link|${link.address}`
      const { name, text } = link
      const fault = found.get(key) ?? { key, kind: 'link', name, text, bad: true, about: aboutLink(link, answer), link: { address: link.address, about: plainlyAboutLink(link, answer) }, places: [] }
      found.set(key, fault)
      fault.places.push({ pane, layers: link.layers ?? [] })
    }
  }
  return [...found.values()]
}

/** Every place that can be followed, once. */
export const toFollow = (all: Leading[]) => [...new Set(all.flatMap(({ links }) => (links ?? []).filter(({ problem }) => !problem).map(({ address }) => address)))]

const PROBLEMS: Record<string, string> = { crashed: 'crashed', asking: 'waits for an answer', missing: 'has no page' }

/** What the look couldn't tell, in whole sentences. */
export function unknowns(all: Checked[], widthOf: (pane: number) => number): string[] {
  const most = (of: (one: Checked) => number) => Math.max(0, ...all.map(of))
  const [unsure, apart, left] = [most(({ unsure }) => unsure), most(({ apart }) => apart), most(({ left }) => left)]
  return [
    ...all.filter(({ problem }) => problem).map(({ pane, problem }) => `The ${widthOf(pane)} pane ${PROBLEMS[problem] ?? "didn't answer in time"}, so it wasn't looked at.`),
    ...(unsure ? [`${unsure === 1 ? '1 text lies' : `${unsure} texts lie`} over a picture or an effect. Look at ${unsure === 1 ? 'it' : 'them'} yourself.`] : []),
    ...(apart ? [`${apart === 1 ? "1 frame from another site wasn't" : `${apart} frames from other sites weren't`} looked at.`] : []),
    ...(left ? [`There are ${left} more than fit here. Fix some of these first.`] : []),
  ]
}
