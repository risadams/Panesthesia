import { describe, expect, it } from 'vitest'

const styles = Object.values(import.meta.glob<string>('../style.css', { query: '?raw', import: 'default', eager: true }))[0]

/** The colours that the stylesheet names, for a light window or a dark one. */
function colours(dark: boolean): Record<string, string> {
  return Object.fromEntries([...styles.matchAll(/--([\w-]+): light-dark\((#[0-9a-f]{6}), (#[0-9a-f]{6})\);/g)].map(([, name, ...values]) => [name, values[Number(dark)]]))
}

function brightness(colour: string): number {
  const [red, green, blue] = [1, 3, 5].map((at) => {
    const part = parseInt(colour.slice(at, at + 2), 16) / 255
    return part <= 0.04045 ? part / 12.92 : ((part + 0.055) / 1.055) ** 2.4
  })
  return 0.2126 * red + 0.7152 * green + 0.0722 * blue
}

function contrast(one: string, other: string): number {
  const [dark, light] = [brightness(one), brightness(other)].sort((a, b) => a - b)
  return (light + 0.05) / (dark + 0.05)
}

describe.each([
  ['light', colours(false)],
  ['dark', colours(true)],
])('the %s colours', (_, all) => {
  // Rose and teal text is only for paper.
  it.each([
    ['paper', ['ink', 'quiet', 'wrong', 'waiting', 'good', 'rose', 'teal']],
    ['warm', ['ink', 'quiet', 'wrong']],
    ['deep', ['ink', 'quiet', 'wrong']],
  ])('can be read on %s', (ground, texts) => {
    for (const text of texts) expect(contrast(all[text], all[ground]), text).toBeGreaterThanOrEqual(4.5)
    expect(contrast(all.edge, all[ground]), 'edge').toBeGreaterThanOrEqual(3)
  })

  it('can be read on rose', () => {
    expect(contrast(all['on-rose'], all.rose)).toBeGreaterThanOrEqual(4.5)
  })
})
