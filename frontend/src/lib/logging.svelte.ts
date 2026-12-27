import { contrast, hex, read, type Colour } from './colour'

/** How the console works, as it was left. */
const KEPT = 'console'
const usual = { keep: false, times: false, ahead: true }
export type Way = keyof typeof usual

function kept(): typeof usual {
  try {
    const all = Object(JSON.parse(localStorage.getItem(KEPT) ?? '{}'))
    return { keep: all.keep === true, times: all.times === true, ahead: all.ahead !== false }
  } catch {
    return usual // It is as good as none.
  }
}
export const ways = $state(kept())
export function setWay(way: Way, on: boolean) {
  ways[way] = on
  localStorage.setItem(KEPT, JSON.stringify(ways))
}

/** The nearest colour that can be read on a ground. */
export function legible(colour: Colour, ground: Colour, least = 5): Colour {
  const [white, black]: Colour[] = [[255, 255, 255], [0, 0, 0]]
  const to = contrast(white, ground) > contrast(black, ground) ? white : black
  for (let part = 0; part < 1; part += 0.1) {
    const mixed = colour.map((one, i) => Math.round(one + (to[i] - one) * part)) as Colour
    if (contrast(mixed, ground) >= least) return mixed
  }
  return to
}

/** What a page may do to its own words with %c, so that they can still be read on this paper. */
export function dressed(css: string, paper: Colour, ink: Colour): string {
  if (!css) return ''
  const { style } = document.createElement('span')
  style.cssText = css
  const ground = read(style.backgroundColor)
  const colour = read(style.color)
  const all: string[] = []
  if (ground) all.push(`background: ${hex(ground)}; padding: 1px 5px; border-radius: 3px`)
  if (colour || ground) all.push(`color: ${hex(legible(colour ?? ink, ground ?? paper))}`)
  if (style.fontWeight) all.push(`font-weight: ${style.fontWeight}`)
  if (style.fontStyle) all.push(`font-style: ${style.fontStyle}`)
  if (style.textDecorationLine) all.push(`text-decoration-line: ${style.textDecorationLine}`)
  return all.join('; ')
}
