import type { Device, Pane } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
import { mine } from './mine.svelte'
import { namedOf } from './named'

/** A pane that can be added, before it has a number. */
export type Wanted = Omit<Pane, 'id'>

const plain = { touch: false, scheme: '', motion: '', agent: '', density: 1 }
const touch = (agent: string, density: number) => ({ ...plain, touch: true, agent, density })

export const DEVICES: { group: string; all: { name: string; pane: Wanted }[] }[] = [
  {
    group: 'Phones',
    all: [
      { name: 'Small phone', pane: { width: 360, height: 740, ...touch('android', 3) } },
      { name: 'Phone', pane: { width: 390, height: 844, ...touch('iphone', 3) } },
      { name: 'Large phone', pane: { width: 430, height: 932, ...touch('iphone', 3) } },
    ],
  },
  {
    group: 'Tablets',
    all: [
      { name: 'Tablet', pane: { width: 768, height: 1024, ...touch('safari', 2) } },
      { name: 'Large tablet', pane: { width: 834, height: 1194, ...touch('safari', 2) } },
    ],
  },
  {
    group: 'Desktops',
    all: [
      { name: 'Small laptop', pane: { width: 1024, height: 768, ...plain } },
      { name: 'Laptop', pane: { width: 1280, height: 800, ...plain } },
      { name: 'Desktop', pane: { width: 1440, height: 900, ...plain } },
      { name: 'Wide', pane: { width: 1920, height: 1080, ...plain } },
    ],
  },
]

/** How dense the screen of something that wide mostly is. */
const usualDensity = (width: number, touch: boolean) => (!touch ? 1 : width < 600 ? 3 : 2)

/** A pane of any other size. It is a phone or a tablet if it is as narrow as one. */
export function ownSize(width: number, height: number): Wanted {
  return { width, height, ...plain, touch: width < 1000, density: usualDensity(width, width < 1000) }
}

/** A pane of a size that someone has named. */
export const ofDevice = ({ width, height, touch }: Device): Wanted => ({ width, height, ...plain, touch, density: usualDensity(Math.min(width, height), touch) })

/** What to call a pane: the device it is the size of, whichever way that is held. */
export function nameOf(pane: Pick<Pane, 'width' | 'height' | 'scheme' | 'network' | 'slowed' | 'density' | 'notch' | 'bars'>): string {
  const { width, height } = pane
  // Someone's own name for a size comes before the usual one.
  const devices = [...mine.devices.map((device) => ({ name: device.name, pane: ofDevice(device) })), ...DEVICES.flatMap(({ all }) => all)]
  const named = namedOf(pane)
  const byName = named && (named.pane.width === width ? named.name : `${named.name}, on its side`)
  const found =
    byName ??
    devices.find((device) => device.pane.width === width && device.pane.height === height)?.name ??
    devices.find((device) => device.pane.touch && device.pane.width === height && device.pane.height === width)?.name.concat(', on its side')
  const name = found ?? `${width} × ${height}`
  return [name, pane.scheme, slowedBy(pane)].filter(Boolean).join(', ')
}

export const NETWORKS: Record<string, string> = { fair: '4G', slow: 'poor 4G', slower: '3G', none: 'no network' }

/** What holds a pane back, if anything does. */
export function slowedBy({ network, slowed }: Pick<Pane, 'network' | 'slowed'>): string {
  return [network && NETWORKS[network], (slowed ?? 0) > 1 && `${slowed}× slower`].filter(Boolean).join(', ')
}
