import { describe, expect, it } from 'vitest'

// Every theme can be read: what is written holds 4.5:1 on each ground it lies on, and 7:1 in High
// Contrast, and the edges of what is pressed hold 3:1 (docs/BRAND.md, Themes).

const styles = Object.values(import.meta.glob('../style.css', { query: '?raw', import: 'default', eager: true }) as Record<string, string>)[0]

/** The colours that a block sets, for a light window or a dark one. */
function colours(selector: string, dark: boolean): Record<string, string> {
  const block = styles.split(`\n${selector} {\n`)[1]?.split('\n}')[0]
  if (!block) throw new Error(`style.css has no ${selector}`)
  const set: Record<string, string> = {}
  for (const [, name, light, other] of block.matchAll(/--([\w-]+): (?:light-dark\()?(#[0-9a-f]{6})(?:, (#[0-9a-f]{6})\))?;/g)) set[name] = dark ? (other ?? light) : light
  return set
}

function contrast(one: string, other: string): number {
  const bright = (hex: string) => {
    const [red, green, blue] = [1, 3, 5].map((at) => parseInt(hex.slice(at, at + 2), 16) / 255).map((part) => (part <= 0.04045 ? part / 12.92 : ((part + 0.055) / 1.055) ** 2.4))
    return 0.2126 * red + 0.7152 * green + 0.0722 * blue
  }
  const [low, high] = [bright(one), bright(other)].sort((a, b) => a - b)
  return (high + 0.05) / (low + 0.05)
}

const TEXT = ['ink', 'quiet', 'still', 'good', 'waiting', 'wrong', 'named']
const GROUNDS = ['paper', 'warm', 'deep']

describe.each(['ink', 'corporate', 'phosphor', 'contrast'])('%s', (look) => {
  it.each(['light', 'dark'])('can be read in a %s window', (mode) => {
    const all = { ...colours(':root', mode === 'dark'), ...(look === 'ink' ? {} : colours(`:root[data-ui-theme='${look}']`, mode === 'dark')) }
    const least = look === 'contrast' ? 7 : 4.5
    const faint = (pairs: string[][], floor: number) => pairs.filter(([one, other]) => contrast(all[one], all[other]) < floor).map(([one, other]) => `${one} on ${other}: ${contrast(all[one], all[other]).toFixed(2)}`)
    expect(faint(TEXT.flatMap((text) => GROUNDS.map((ground) => [text, ground])), least)).toEqual([])
    expect(faint([['on-accent', 'accent'], ['accent', 'paper'], ['paper', 'ink'], ['rail-ink', 'rail'], ['rail-quiet', 'rail']], least)).toEqual([])
    // A line of the console with something wrong lies on a hint of its colour.
    for (const kind of ['wrong', 'waiting']) {
      const mixed = [1, 3, 5].map((at) => Math.round(parseInt(all[kind].slice(at, at + 2), 16) * 0.05 + parseInt(all.paper.slice(at, at + 2), 16) * 0.95))
      all[`a hint of ${kind}`] = `#${mixed.map((part) => part.toString(16).padStart(2, '0')).join('')}`
      expect(faint(TEXT.map((text) => [text, `a hint of ${kind}`]), least)).toEqual([])
    }
    expect(faint([...GROUNDS.map((ground) => ['edge', ground]), ['accent', 'deep'], ['rail-accent', 'rail']], 3)).toEqual([])
  })
})
