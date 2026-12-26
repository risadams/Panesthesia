/** Red, green and blue, each from 0 to 255. */
export type Colour = [number, number, number]

export function fromHex(hex: string): Colour | undefined {
  const all = /^#?([0-9a-f]{3}|[0-9a-f]{6})$/i.exec(hex.trim())?.[1]
  if (!all) return undefined
  const pairs = all.length === 3 ? [...all].map((one) => one + one) : [all.slice(0, 2), all.slice(2, 4), all.slice(4)]
  return pairs.map((pair) => parseInt(pair, 16)) as Colour
}

/** Whatever CSS takes for a colour, unless something would show through it. */
export function read(typed: string): Colour | undefined {
  const text = typed.trim()
  const hex = fromHex(text)
  if (hex) return hex
  if (!text || !CSS.supports('color', text) || /var\(|currentcolor|inherit|initial|unset|revert/i.test(text)) return undefined
  const canvas = document.createElement('canvas')
  canvas.width = canvas.height = 1
  const drawing = canvas.getContext('2d')
  if (!drawing) return undefined
  drawing.fillStyle = text
  drawing.fillRect(0, 0, 1, 1)
  const [red, green, blue, all] = drawing.getImageData(0, 0, 1, 1).data
  return all === 255 ? [red, green, blue] : undefined
}

const round = (value: number, places = 0) => String(Number(value.toFixed(places)))
const linear = (part: number) => (part / 255 <= 0.04045 ? part / 255 / 12.92 : ((part / 255 + 0.055) / 1.055) ** 2.4)

export const hex = (colour: Colour) => `#${colour.map((part) => part.toString(16).padStart(2, '0')).join('')}`

function hsl(colour: Colour): string {
  const [red, green, blue] = colour.map((part) => part / 255)
  const [most, least] = [Math.max(red, green, blue), Math.min(red, green, blue)]
  const [span, light] = [most - least, (most + least) / 2]
  const turn = span === 0 ? 0 : most === red ? (green - blue) / span + (green < blue ? 6 : 0) : most === green ? (blue - red) / span + 2 : (red - green) / span + 4
  const full = span === 0 ? 0 : span / (1 - Math.abs(2 * light - 1))
  return `hsl(${round(turn * 60)} ${round(full * 100)}% ${round(light * 100)}%)`
}

// The numbers are from the definition of Oklab, https://bottosson.github.io/posts/oklab/.
function oklch(colour: Colour): string {
  const [red, green, blue] = colour.map(linear)
  const long = Math.cbrt(0.4122214708 * red + 0.5363325363 * green + 0.0514459929 * blue)
  const medium = Math.cbrt(0.2119034982 * red + 0.6806995451 * green + 0.1073969566 * blue)
  const short = Math.cbrt(0.0883024619 * red + 0.2817188376 * green + 0.6299787005 * blue)
  const light = 0.2104542553 * long + 0.793617785 * medium - 0.0040720468 * short
  const a = 1.9779984951 * long - 2.428592205 * medium + 0.4505937099 * short
  const b = 0.0259040371 * long + 0.7827717662 * medium - 0.808675766 * short
  const strong = Math.hypot(a, b)
  const turn = strong < 0.0005 ? 0 : ((Math.atan2(b, a) * 180) / Math.PI + 360) % 360
  return `oklch(${round(light * 100, 1)}% ${round(strong, 3)} ${round(turn, 1)})`
}

/** Each way to write it that CSS has. */
export const WAYS: Record<string, (colour: Colour) => string> = { hex, rgb: (colour) => `rgb(${colour.join(' ')})`, hsl, oklch }

/** How well two can be told apart, from 1 to 21, as WCAG 2 counts it. */
export function contrast(one: Colour, other: Colour): number {
  const [light, dark] = [one, other]
    .map((colour) => {
      const [red, green, blue] = colour.map(linear)
      return 0.2126 * red + 0.7152 * green + 0.0722 * blue
    })
    .sort((a, b) => b - a)
  return (light + 0.05) / (dark + 0.05)
}

/** What a contrast is enough for. */
export function enough(ratio: number): string {
  if (ratio >= 7) return 'Enough for any text, by the strictest rule too (AAA)'
  if (ratio >= 4.5) return 'Enough for any text (AA)'
  if (ratio >= 3) return 'Enough for large text, icons and the edges of fields (AA). Too faint for other text'
  return 'Too faint for text or icons'
}

/** It isn't rounded up to what it doesn't reach. */
export const ratioOf = (ratio: number) => `${Math.floor(ratio * 100) / 100}:1`
