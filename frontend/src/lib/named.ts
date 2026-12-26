import type { Wanted } from './devices'

export interface Named {
  name: string
  /** Other words that find it. */
  words: string
  pane: Wanted
  /** What the bars take when it is held on its side. */
  lying?: number
  /** What a foldable is once it is opened or folded. */
  other?: string
}

const about = { touch: true, scheme: '', motion: '' }

/**
 * Sizes are those of the whole screen. The notch is what the system keeps free at the top, and the bars are
 * what a tab in the device's own browser has less than the screen, with everything out.
 */
const iphone = (name: string, width: number, height: number, notch: number, page: number, words = ''): Named => ({
  name,
  words: `apple ios phone ${words}`,
  pane: { ...about, width, height, agent: 'iphone', density: 3, notch, strip: 34, bars: height - page },
  lying: 50,
})
const android = (name: string, width: number, height: number, density: number, page: number, words = ''): Named => ({
  name,
  words: `android phone ${words}`,
  pane: { ...about, width, height, agent: 'android', density, bars: height - page },
  lying: 52,
})
const ipad = (name: string, width: number, height: number, words = ''): Named => ({
  name,
  words: `apple tablet ios ${words}`,
  pane: { ...about, width, height, agent: 'safari', density: 2, strip: 20 },
})

export const NAMED: Named[] = [
  iphone('iPhone 17 Pro Max', 440, 956, 62, 763, '16'),
  iphone('iPhone 17 and 17 Pro', 402, 874, 62, 681, '16'),
  iphone('iPhone Air', 420, 912, 68, 719),
  iphone('iPhone 16 and 15', 393, 852, 59, 659, 'pro 14'),
  iphone('iPhone 16 Plus and 15 Plus', 430, 932, 59, 739, 'pro max 14'),
  iphone('iPhone 14, 13 and 12', 390, 844, 47, 664, 'pro'),
  iphone('iPhone 13 mini', 375, 812, 50, 629, '12'),
  { name: 'iPhone SE', words: 'apple ios phone small 8 7 6', pane: { ...about, width: 375, height: 667, agent: 'iphone', density: 2 } },
  android('Pixel 10 Pro XL and 9 Pro XL', 448, 997, 3, 921, 'google 8'),
  android('Pixel 10 Pro and 9 Pro', 427, 952, 3, 876, 'google'),
  android('Pixel 10 and 9', 412, 924, 2.625, 848, 'google'),
  android('Pixel 8 and 7', 412, 915, 2.625, 839, 'google 6 7a 8a'),
  android('Galaxy S24', 360, 780, 3, 704, 'samsung s25 s23'),
  { ...android('Galaxy Z Fold 7, folded', 360, 840, 3, 764, 'samsung foldable cover'), other: 'Galaxy Z Fold 7, open' },
  { ...android('Galaxy Z Fold 7, open', 984, 1092, 2, 1016, 'samsung foldable unfolded'), other: 'Galaxy Z Fold 7, folded' },
  { ...android('Galaxy Z Flip 7, open', 360, 840, 3, 764, 'samsung foldable unfolded'), other: 'Galaxy Z Flip 7, folded' },
  { ...android('Galaxy Z Flip 7, folded', 474, 524, 2, 448, 'samsung foldable cover'), other: 'Galaxy Z Flip 7, open' },
  ipad('iPad mini', 744, 1133),
  ipad('iPad and iPad Air', 820, 1180, '11 10'),
  ipad('iPad Pro 11', 834, 1210),
  ipad('iPad Pro 13', 1032, 1376, 'air'),
]

/** Those that have every word that was typed. The ones that are called so come first, then those with the words in their name. */
export function namedLike(typed: string): Named[] {
  const words = typed.toLowerCase().split(/\s+/).filter(Boolean)
  const has = (text: string) => words.every((word) => text.toLowerCase().includes(word))
  const far = ({ name }: Named) => (name.toLowerCase().includes(words.join(' ')) ? 0 : has(name) ? 1 : 2)
  return NAMED.filter(({ name, words: more }) => has(`${name} ${more}`)).sort((a, b) => far(a) - far(b))
}

type Sized = Pick<Wanted, 'width' | 'height' | 'density' | 'notch' | 'bars'>

/** The device that a pane is, whichever way it is held. */
export function namedOf({ width, height, density, notch = 0, bars = 0 }: Sized): Named | undefined {
  if (!notch && !bars) return undefined // It is only as large as one.
  return NAMED.find(({ pane, lying }) => {
    if (pane.density !== density || (pane.notch ?? 0) !== notch) return false
    if (pane.width === width && pane.height === height) return (pane.bars ?? 0) === bars
    return pane.width === height && pane.height === width && (lying ?? 0) === bars
  })
}

/** What becomes of a pane that is turned. A device's bars take less on its side, and none may take over half. */
export function turned(pane: Sized): Partial<Wanted> {
  const now = { width: pane.height, height: pane.width }
  if (!pane.bars) return now
  const named = namedOf(pane)
  if (named) return { ...now, bars: named.pane.width === pane.width ? named.lying : named.pane.bars }
  return { ...now, bars: Math.min(pane.bars, Math.floor(now.height / 2)) }
}

/** What a foldable is the other way, if a pane is one. */
export function foldOf(pane: Sized): Named | undefined {
  const other = namedOf(pane)?.other
  return other === undefined ? undefined : NAMED.find(({ name }) => name === other)
}
