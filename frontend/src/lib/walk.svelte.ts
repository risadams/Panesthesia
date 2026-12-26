import type { Walked } from '../../bindings/github.com/risadams/panesthesia/internal/panes'

/** The walk through a site, which goes on while something else is shown. */
export const walk = $state<{ by: string; list: string; most: number; from: string; going: boolean; walked: Walked[]; end?: Walked; widths: Record<number, number> }>({ by: 'links', list: '', most: 20, from: '', going: false, walked: [], widths: {} })
