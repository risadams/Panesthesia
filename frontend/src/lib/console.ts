import type { Errors, Line } from '../../bindings/github.com/risadams/panesthesia/internal/panes'

/** Counts the errors as Go does when it tells of them. */
export function errorsOf(lines: Line[]): Errors {
  const wrong = lines.filter(({ kind }) => kind === 'error')
  const panes: Record<number, number> = {}
  for (const { said } of wrong) for (const { pane } of said ?? []) panes[pane] = (panes[pane] ?? 0) + 1
  return { lines: wrong.length, panes }
}
