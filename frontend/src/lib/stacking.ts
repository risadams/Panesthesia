import type { Box, Plate, Sheet } from '../../bindings/github.com/risadams/panesthesia/internal/panes'

/** Why something is a sheet of its own, in a few words. */
export function reasonOf({ why, z }: Pick<Plate, 'why' | 'z'>): string {
  if (why === 'page') return 'the page as a whole'
  if (why === 'top') return 'opened over the whole page'
  if (why === '') return z ? `z-index ${z}, which does nothing here` : 'later in the page'
  if (why === 'position') return z ? `fixed or sticky, z-index ${z}` : 'fixed or sticky'
  if (why === 'z-index') return `z-index ${z}`
  return z ? `by its ${why}, z-index ${z}` : `by its ${why}`
}

export const meets = (one: Box, other: Box) => one.x < other.x + other.width && other.x < one.x + one.width && one.y < other.y + other.height && other.y < one.y + one.height

/** How high each sheet lies: on the highest of those under it that it touches. Those that don't touch can lie side by side. */
export function heights(sheets: Pick<Sheet, 'box'>[]): number[] {
  const all: number[] = []
  for (const [i, { box }] of sheets.entries()) all.push(sheets.slice(0, i).reduce((most, under, at) => (meets(under.box, box) ? Math.max(most, all[at] + 1) : most), 0))
  return all
}
