/** The pages that are open at once. The panes show one of them, and of the others there is only this. */
export interface Tabs {
  all: string[]
  /** Which one shows. */
  at: number
}

const KEPT = 'tabs'
export const MOST = 30

/** An address as it is kept: without a name and a password. */
function kept(address: string) {
  const at = new URL(address)
  at.username = at.password = ''
  return at.href
}

/** Reads what was kept. Whatever isn't the address of a page is left out. */
export function understand(text: string | null): Tabs {
  let was: { all?: unknown; at?: unknown }
  try {
    was = Object(JSON.parse(text ?? '{}'))
  } catch {
    return { all: [], at: 0 }
  }
  const all = (Array.isArray(was.all) ? was.all : []).filter((one): one is string => typeof one === 'string' && /^https?:\/\/./.test(one) && URL.canParse(one)).slice(0, MOST)
  return { all, at: Number.isInteger(was.at) && (was.at as number) in all ? (was.at as number) : 0 }
}

/** Has the one that shows be somewhere else. */
export function moved({ all, at }: Tabs, address: string): Tabs {
  if (!URL.canParse(address)) return { all, at }
  return { all: all.length > 0 ? all.with(at, kept(address)) : [kept(address)], at }
}

/** Adds one beside the one that shows, at the same page, and shows it. */
export const added = ({ all, at }: Tabs): Tabs => (all.length === 0 || all.length >= MOST ? { all, at } : { all: all.toSpliced(at + 1, 0, all[at]), at: at + 1 })

/** Leaves one out. If it was the one that shows, the next does, or the one before it. */
export function closed({ all, at }: Tabs, which: number): Tabs {
  const left = all.toSpliced(which, 1)
  return { all: left, at: Math.max(0, Math.min(which < at ? at - 1 : at, left.length - 1)) }
}

/** What a tab is called: its page, and its site as well if they aren't all of one. */
export function called(address: string, all: string[]): string {
  const { origin, host, pathname, search, hash } = new URL(address)
  const page = `${pathname}${search}${hash}`
  return all.every((one) => new URL(one).origin === origin) && page !== '/' ? page : `${host}${page === '/' ? '' : page}`
}

export const recall = () => understand(localStorage.getItem(KEPT))
export function remember(tabs: Tabs) {
  // One tab is the page that is open, which is kept anyway.
  if (tabs.all.length > 1) localStorage.setItem(KEPT, JSON.stringify(tabs))
  else localStorage.removeItem(KEPT)
}
