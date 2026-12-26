import type { Block, Icon, Manifest } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
import type { Row } from './share'

type Thing = Record<string, unknown>

/** A kind that search results have a form of their own for, by what Google says of it. */
interface Kind {
  /** How results show it. */
  as: string
  /** Its name, and the names of what is a kind of it. */
  types: string[]
  /** What it's not shown without. One of several is enough where | is between them. */
  needs?: string[]
  /** What makes more of it. */
  better?: string[]
}

const words = (text: string) => text.split(' ')

const KINDS: Kind[] = [
  { as: 'an article', types: words('Article NewsArticle BlogPosting'), better: words('headline image datePublished author.name') },
  { as: 'the path to the page', types: ['BreadcrumbList'], needs: words('itemListElement itemListElement.position itemListElement.name|itemListElement.item.name') },
  { as: 'a course in a list', types: ['Course'], needs: words('name description'), better: ['provider'] },
  { as: 'a set of data', types: ['Dataset'], needs: words('name description'), better: words('creator license') },
  {
    as: 'an event', types: words('Event BusinessEvent ChildrensEvent ComedyEvent CourseInstance DanceEvent EducationEvent ExhibitionEvent Festival FoodEvent LiteraryEvent MusicEvent SaleEvent ScreeningEvent SocialEvent SportsEvent TheaterEvent VisualArtsEvent'),
    needs: words('name startDate location.address|location.url'), better: words('image endDate offers description eventStatus'),
  },
  { as: 'a post in a forum', types: words('DiscussionForumPosting SocialMediaPosting'), needs: words('author.name datePublished text|image|video'), better: words('headline url') },
  {
    as: 'a job', types: ['JobPosting'], needs: words('title description datePosted hiringOrganization jobLocation|applicantLocationRequirements'),
    better: words('validThrough employmentType baseSalary'),
  },
  {
    as: 'a business near by', types: words('LocalBusiness AutoRepair Bakery BarOrPub CafeOrCoffeeShop ClothingStore Dentist ElectronicsStore FastFoodRestaurant FinancialService FoodEstablishment GroceryStore HairSalon HealthClub HomeAndConstructionBusiness Hotel LegalService LodgingBusiness MedicalBusiness Pharmacy ProfessionalService RealEstateAgent Restaurant Store TravelAgency'),
    needs: words('name address'), better: words('telephone openingHoursSpecification url geo priceRange'),
  },
  { as: 'a film in a list', types: ['Movie'], needs: words('name image') },
  { as: 'an organisation', types: words('Organization Corporation NewsMediaOrganization OnlineBusiness OnlineStore'), better: words('name url logo') },
  { as: 'a product', types: words('Product ProductGroup'), needs: words('name offers|review|aggregateRating'), better: words('image offers.price|offers.lowPrice|offers.priceSpecification.price aggregateRating|review') },
  { as: "somebody's profile", types: ['ProfilePage'], needs: ['mainEntity.name'], better: words('mainEntity.image mainEntity.description') },
  { as: 'a question and its answers', types: ['QAPage'], needs: words('mainEntity.name mainEntity.answerCount mainEntity.acceptedAnswer|mainEntity.suggestedAnswer') },
  { as: 'a recipe', types: ['Recipe'], needs: words('name image'), better: words('recipeIngredient recipeInstructions totalTime aggregateRating video') },
  { as: 'a review', types: words('Review CriticReview'), needs: words('author itemReviewed.name reviewRating.ratingValue'), better: ['datePublished'] },
  {
    as: 'an app', types: words('SoftwareApplication MobileApplication WebApplication'), needs: words('name offers.price aggregateRating|review'),
    better: words('applicationCategory operatingSystem'),
  },
  { as: 'a video', types: ['VideoObject'], needs: words('name thumbnailUrl uploadDate'), better: words('description duration contentUrl|embedUrl') },
]

const isThing = (what: unknown): what is Thing => typeof what === 'object' && what !== null && !Array.isArray(what)
const asList = (what: unknown): unknown[] => (Array.isArray(what) ? what : [what])

/** The types of a thing, without the address that they can be written with. */
export const typesOf = (thing: Thing) =>
  asList(thing['@type'])
    .filter((type) => typeof type === 'string')
    .flatMap((type) => type.split(' '))
    .map((type) => type.replace(/^.*[/#:]/, ''))
    .filter(Boolean)

/** Whether a thing says something at a path. In a list, each one has to. */
function has(what: unknown, path: string[], all: Map<string, Thing>): boolean {
  if (Array.isArray(what)) return what.length > 0 && what.every((one) => has(one, path, all))
  if (!path.length) return what !== undefined && what !== null && what !== ''
  if (!isThing(what)) return false
  // One that is only named is told of somewhere else on the page.
  const id = what['@id']
  const whole = Object.keys(what).length === 1 && typeof id === 'string' ? (all.get(id) ?? what) : what
  return has(whole[path[0]], path.slice(1), all)
}

const lacks = (thing: Thing, wanted: string[] = [], all: Map<string, Thing>) => wanted.filter((one) => !one.split('|').some((path) => has(thing, path.split('.'), all))).map((one) => one.split('|').join(' or '))

export interface Piece {
  from: string
  /** What it is, or nothing if that isn't said or can't be read. */
  type: string
  /** A name of its own, to tell two of a type apart. */
  name: string
  /** How search results show it, if they have a form for it. */
  as?: string
  problem?: string
  needs: string[]
  better: string[]
  text: string
}

/** The things in the page's structured data, and what each lacks. */
export function pieces(blocks: Block[]): Piece[] {
  const things: { from: string; thing: Thing }[] = []
  const bad: Piece[] = []
  for (const { from, text, cut } of blocks) {
    const fault = (problem: string) => bad.push({ from, type: '', name: '', problem, needs: [], better: [], text })
    if (cut) {
      fault("It's too long to be read here")
      continue
    }
    try {
      const read: unknown = JSON.parse(text)
      const found = asList(read).flatMap((one) => (isThing(one) && Array.isArray(one['@graph']) ? one['@graph'] : [one])).filter(isThing)
      if (!found.length) fault('There is nothing in it')
      things.push(...found.map((thing) => ({ from, thing })))
    } catch (problem) {
      fault(`It isn't JSON that can be read. ${problem instanceof Error ? problem.message : ''}`.trim())
    }
  }
  const all = new Map(things.flatMap(({ thing }) => (typeof thing['@id'] === 'string' && Object.keys(thing).length > 1 ? [[thing['@id'], thing] as const] : [])))
  return [
    ...bad,
    ...things.map(({ from, thing }) => {
      const types = typesOf(thing)
      const kind = KINDS.find((one) => types.some((type) => one.types.includes(type)))
      const name = [thing.name, thing.headline].find((one) => typeof one === 'string') ?? ''
      return {
        from, type: types.join(', '), name, as: kind?.as, needs: lacks(thing, kind?.needs, all), better: lacks(thing, kind?.better, all),
        text: JSON.stringify(thing, null, 2), ...(types.length ? {} : { problem: "It doesn't say what it is, with @type" }),
      }
    }),
  ]
}

const large = (icons: Icon[], least: number) => icons.some(({ problem, width, height, sizes }) => !problem && (Math.min(width, height) >= least || (!width && sizes === 'any')))

/** What a manifest has of all that installing the site needs, and what is wrong with it. */
export function manifestRows({ name, short, start, display, theme, back, icons: named }: Manifest): Row[] {
  const icons = named ?? []
  const row = (tag: string, value: string, note: string, wrong = false): Row => (value ? { tag, value } : { tag, value: '', note, wrong })
  const shown = ['standalone', 'fullscreen', 'minimal-ui'].includes(display)
  const missing = [192, 512].filter((least) => !large(icons, least))
  return [
    row('name', name, short ? 'The short name is used' : 'The site needs a name to be installed', !short),
    row('short_name', short, 'The name is used, and may be cut off under an icon'),
    row('start_url', start, 'The page that installed it is opened'),
    { tag: 'display', value: display, ...(shown ? {} : { note: 'Browsers offer to install a site that is standalone, fullscreen or minimal-ui', wrong: true }) },
    row('theme_color', theme, 'The window has the colours of the system'),
    row('background_color', back, 'It opens on white'),
    { tag: 'icons', value: icons.length ? String(icons.length) : '', ...(missing.length ? { note: `None that works is ${missing.map((side) => `${side} × ${side}`).join(' or ')} or larger`, wrong: true } : {}) },
  ]
}

/** What there is to know about one icon. */
export function iconNote({ problem, status, width, height, sizes }: Icon): { note: string; wrong: boolean } {
  if (problem === 'large') return { note: 'Over 10 MB', wrong: true }
  if (problem === 'unreadable') return { note: "It isn't a picture that can be read", wrong: true }
  if (problem) return { note: status ? `The server answers ${status}` : "It can't be reached", wrong: true }
  if (!width) return { note: 'A drawing, of any size', wrong: false }
  const real = `${width} × ${height}`
  const right = sizes.toLowerCase().split(/\s+/).some((size) => size === 'any' || size === `${width}x${height}`)
  return right ? { note: real, wrong: false } : { note: sizes ? `It's ${real}, not ${sizes}` : `${real}. The manifest doesn't say so`, wrong: true }
}

export interface Cut {
  system: string
  icon?: Icon
  shape: 'rounded' | 'circle' | 'plain'
  /** Whether it is put whole on white, and not cut. */
  inset?: boolean
  about: string
}

/** Which icon each system takes, and what it does to it. */
export function cuts({ icons: named, touch }: Manifest): Cut[] {
  const works = (named ?? []).filter(({ problem, drawn }) => !problem && drawn)
  const largest = (icons: Icon[]) => icons.toSorted((a, b) => (b.width || 9999) - (a.width || 9999)).at(0)
  const meant = (purpose: string) => largest(works.filter((icon) => (icon.purpose || 'any').toLowerCase().split(/\s+/).includes(purpose)))
  const [any, maskable] = [meant('any'), meant('maskable')]
  const own = touch?.address && !touch.problem && touch.drawn ? touch : undefined
  const none = 'There is none, so it gets a letter'
  return [
    { system: 'iPhone', icon: own ?? any, shape: 'rounded', about: own ? 'The apple-touch-icon, with its corners cut off' : any ? "The page has no apple-touch-icon, so it's one from the manifest. What is seen through is black" : none },
    maskable
      ? { system: 'Android', icon: maskable, shape: 'circle', about: 'The maskable icon, cut to a circle or another shape' }
      : { system: 'Android', icon: any, shape: 'circle', inset: true, about: any ? 'No icon is maskable, so it gets a white edge' : none },
    { system: 'Desktop', icon: any, shape: 'plain', about: any ? 'As it is' : none },
  ]
}

const KEPT: Record<string, string> = {
  'not-from-secure-origin': "It isn't served over HTTPS",
  'no-manifest': 'The page names no manifest',
  'manifest-empty': "The manifest can't be fetched, or is empty",
  'start-url-not-valid': 'The start address is missing or of another site',
  'manifest-missing-name-or-short-name': 'It has no name',
  'manifest-display-not-supported': 'Its display is not standalone, fullscreen or minimal-ui',
  'manifest-display-override-not-supported': 'Its display_override is not standalone, fullscreen or minimal-ui',
  'manifest-missing-suitable-icon': 'No icon is a PNG, SVG or WebP of at least %s pixels',
  'no-acceptable-icon': 'No icon is a square of at least %s pixels',
  'cannot-download-icon': "The icon can't be fetched",
  'no-icon-available': "The icon can't be read",
  'prefer-related-applications': 'The manifest prefers another app, with prefer_related_applications',
}

/** What the browser says keeps the page from being installed, in words. */
export const keptBy = (kept: string[] | null | undefined) =>
  (kept ?? []).map((said) => {
    const [name, size] = said.split(':')
    return KEPT[name]?.replace('%s', size ?? 'enough') ?? `The browser says ${name}`
  })

/** Where the app starts, if that is an address of the same site as its manifest. */
export function startOf({ address, start }: Manifest): string | undefined {
  try {
    const at = new URL(start, address)
    return start && at.origin === new URL(address).origin ? at.href : undefined
  } catch {
    return undefined
  }
}
