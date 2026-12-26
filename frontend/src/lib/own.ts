import type { Pane } from '../../bindings/github.com/risadams/panesthesia/internal/panes'

type Own = Pick<Pane, 'own' | 'stays'>

/** The site that a pane keeps to, without what every address begins with. */
export const siteOf = (own: string) => own.trim().replace(/^https?:\/\//, '').split(/[/?#]/)[0]

/** What tells one page from another, whatever the scheme. */
function pageOf(address: string) {
  const { host, pathname, search } = new URL(address)
  return host + pathname + search
}

/** Where a pane is, if it isn't where the others being at an address would have it. */
export function strayed({ own, stays }: Own, at: string | undefined, others: string | undefined): string {
  if (!at || !others || (own && stays) || !URL.canParse(at) || !URL.canParse(others)) return ''
  const meant = new URL(others)
  if (own) meant.host = siteOf(own)
  // Setting a host leaves the port that was there, if it has none.
  if (own && !siteOf(own).includes(':')) meant.port = ''
  return pageOf(at) === pageOf(meant.href) ? '' : at.replace(/^https?:\/\//, '')
}
