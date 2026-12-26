import type { Compared, Earlier, Pane } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
import { bytes } from './network'

/** When something was kept, as short as it can be told. */
export function when(at: number, now = Date.now()): string {
  const [then, today] = [new Date(at), new Date(now)]
  const time = then.toLocaleTimeString(undefined, { hour: '2-digit', minute: '2-digit' })
  if (then.toDateString() === today.toDateString()) return `Today at ${time}`
  return `${then.toLocaleDateString(undefined, { day: 'numeric', month: 'short', ...(then.getFullYear() === today.getFullYear() ? {} : { year: 'numeric' }) })} at ${time}`
}

/** What one holds, in a line. */
export const holds = ({ sizes, bytes: size }: Earlier) => `${(sizes ?? []).map(({ width }) => width).join(', ')}. ${bytes(size)}`

export const has = ({ sizes }: Earlier, { width, height }: Pane) => (sizes ?? []).some((size) => size.width === width && size.height === height)

/** How much of the page is another, in words. */
export function told({ boxes, more, part, elsewhere }: Compared): string {
  const count = boxes?.length ?? 0
  const share = part * 100
  const what = count === 0 ? 'Nothing differs.' : `${more ? `More than ${count}` : count} ${count === 1 ? 'part differs' : 'parts differ'}, ${share < 1 ? 'less than 1' : Math.round(share)}% of the page.`
  return elsewhere ? `${what} It was at another address then.` : what
}
