import { LEAST, MOST } from './layout'

/** How the window was left, for the next time it opens. Panes are named by where they are in the row. */
export interface Left {
  row: boolean
  /** Whether each pane is where it was put, which the panes know themselves. */
  free: boolean
  /** Nothing if it was whatever shows every pane. */
  zoom?: number
  focus?: number
  alone: number[]
  together: boolean
  lists: boolean
  /** What the tray showed. */
  bench?: Bench
}

export const BENCHES = ['Console', 'Network', 'Speed', 'Stored', 'Source', 'agent', 'devtools', 'share', 'check', 'compare', 'Depth', 'Flashing', 'Many pages'] as const
export type Bench = (typeof BENCHES)[number]

const KEPT = 'left'

/** Reads what was kept, for that many panes. Whatever makes no sense is as in a new window. */
export function understand(text: string | null, panes: number): Left {
  let was: Partial<Record<keyof Left, unknown>> = {}
  try {
    was = Object(JSON.parse(text ?? '{}'))
  } catch {
    // It is as good as none.
  }
  const isPane = (at: unknown): at is number => Number.isInteger(at) && (at as number) >= 0 && (at as number) < panes
  return {
    row: was.row === true,
    free: was.free === true,
    zoom: typeof was.zoom === 'number' && was.zoom >= LEAST && was.zoom <= MOST ? was.zoom : undefined,
    focus: isPane(was.focus) ? was.focus : undefined,
    alone: Array.isArray(was.alone) ? was.alone.filter(isPane) : [],
    together: was.together !== false,
    lists: was.lists === true,
    bench: BENCHES.find((name) => name === was.bench),
  }
}

export const recall = (panes: number) => understand(localStorage.getItem(KEPT), panes)
export const remember = (left: Left) => localStorage.setItem(KEPT, JSON.stringify(left))
