import type { Device } from '../../bindings/github.com/risadams/panesthesia/internal/panes'

/** The sizes that someone has given a name of their own. */
export const mine = $state<{ devices: Device[] }>({ devices: [] })
