/** What a ruler's numbers can count in, and what each is divided into. */
const STEPS = [
  [50, 10],
  [100, 20],
  [200, 50],
  [500, 100],
  [1000, 200],
]

/** How far apart a ruler's numbers and its smaller ticks are, in the page's pixels. */
export function steps(scale: number) {
  const [number, tick] = STEPS.find(([number]) => number * scale >= 44) ?? STEPS[STEPS.length - 1]
  return { number, tick }
}

/** How wide a number is on a ruler, with the room around it. */
const across = (width: number) => String(width).length * 7.2 + 12

/** The room that a ruler's end takes, where it is dragged. */
const END = 12

/**
 * Which numbers a ruler has room for. Where the site changes comes first, with its number after its
 * mark, or before it if something is in the way there. The ruler's own numbers take what is left.
 */
export function spell(width: number, scale: number, turns: number[]) {
  const taken: [number, number][] = []
  const marks = turns.map((turn) => turn * scale)
  const free = (from: number, to: number) =>
    from >= 0 && !marks.some((mark) => mark > from && mark < to) && !taken.some(([start, end]) => from < end && to > start)
  const end = width * scale - END
  const sides = turns.map((turn, i) => {
    for (const side of ['after', 'before'] as const) {
      const from = side === 'after' ? marks[i] : marks[i] - across(turn)
      if (!free(from, from + across(turn)) || (side === 'after' && from + across(turn) > end)) continue
      taken.push([from, from + across(turn)])
      return side
    }
  })
  const { number } = steps(scale)
  const numbers: number[] = []
  for (let at = number; at * scale + across(at) <= end; at += number) if (!turns.includes(at) && free(at * scale, at * scale + across(at))) numbers.push(at)
  return { sides, numbers }
}
