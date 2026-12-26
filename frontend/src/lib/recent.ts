/** The addresses that were opened last, newest first. They are kept on this computer and go nowhere. */
const KEPT = 'recent'
const MOST = 10

/** Reads what was kept. Whatever isn't the address of a page is left out. */
export function understand(text: string | null): string[] {
  let was: unknown
  try {
    was = JSON.parse(text ?? '[]')
  } catch {
    return []
  }
  return Array.isArray(was) ? was.filter((one): one is string => typeof one === 'string' && /^https?:\/\/./.test(one) && URL.canParse(one)).slice(0, MOST) : []
}

/** Puts an address first. A name and a password in it aren't kept. */
export function withNewest(all: string[], address: string): string[] {
  if (!URL.canParse(address)) return all
  const at = new URL(address)
  at.username = at.password = ''
  return [at.href, ...all.filter((one) => one !== at.href)].slice(0, MOST)
}

/** Those that have what is typed in them. */
export const matching = (all: string[], typed: string) => all.filter((one) => one.toLowerCase().includes(typed.trim().toLowerCase()))

/** What the list under the field offers. */
export interface Offer {
  address: string
  /** What its page is called, if it answers on this computer and says so. */
  title: string
  /** Whether it is there because it answers, and not because it was opened before. */
  here: boolean
}

/** Whether what is typed is in the address or the title of a site. */
export const answers = ({ address, title }: { address: string; title: string }, typed: string) => `${address}\n${title}`.toLowerCase().includes(typed.trim().toLowerCase())

export const recall = () => understand(localStorage.getItem(KEPT))
export function remember(all: string[]) {
  if (all.length > 0) localStorage.setItem(KEPT, JSON.stringify(all))
  else localStorage.removeItem(KEPT)
}
