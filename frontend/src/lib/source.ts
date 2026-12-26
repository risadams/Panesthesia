/** A line of what was sent, of what is there now, or of both where they are the same. */
export interface Pair {
  /** Which line it is, from 1, and what it says. */
  sent?: { line: number; text: string }
  now?: { line: number; text: string }
  same: boolean
}

const LONG = 400 // A page that was made small is one line, which nobody can read or compare.
const LONGEST = 1000

export function linesOf(source: string): string[] {
  return source
    .split(/\r?\n/)
    .flatMap((line) => (line.length > LONG ? line.replaceAll('><', '>\n<').split('\n') : [line]))
    .flatMap((line) => (line.length > LONGEST ? (line.match(/[^]{1,1000}/g) ?? []) : [line]))
}

const MOST = 1500 // How many lines may differ before the rest counts as rewritten.

/**
 * Which lines of the one are in the other, as pairs of places, by the way of Eugene Myers: the path with
 * the fewest lines taken out or put in.
 */
function common(one: string[], other: string[]): [number, number][] {
  const [wide, tall] = [one.length, other.length]
  const reached = new Map<number, number>([[1, 0]])
  const steps: Map<number, number>[] = []
  for (let far = 0; far <= Math.min(wide + tall, MOST); far++) {
    steps.push(new Map(reached))
    for (let slant = -far; slant <= far; slant += 2) {
      const down = slant === -far || (slant !== far && (reached.get(slant - 1) ?? 0) < (reached.get(slant + 1) ?? 0))
      let x = down ? (reached.get(slant + 1) ?? 0) : (reached.get(slant - 1) ?? 0) + 1
      while (x < wide && x - slant < tall && one[x] === other[x - slant]) x++
      reached.set(slant, x)
      if (x >= wide && x - slant >= tall) return back(steps, wide, tall)
    }
  }
  return []
}

function back(steps: Map<number, number>[], wide: number, tall: number): [number, number][] {
  const pairs: [number, number][] = []
  let [x, y] = [wide, tall]
  for (let far = steps.length - 1; far >= 0; far--) {
    const before = steps[far]
    const slant = x - y
    const down = slant === -far || (slant !== far && (before.get(slant - 1) ?? 0) < (before.get(slant + 1) ?? 0))
    const from = down ? slant + 1 : slant - 1
    const x0 = before.get(from) ?? 0
    const y0 = x0 - from
    while (x > Math.max(0, x0) && y > Math.max(0, y0)) pairs.push([--x, --y])
    ;[x, y] = [x0, y0]
  }
  return pairs.reverse()
}

/** Both, line by line, with those that are the same beside each other. */
export function compare(sent: string[], now: string[]): Pair[] {
  // The browser writes the same thing with other spaces at the ends.
  const [one, other] = [sent.map((line) => line.trimEnd()), now.map((line) => line.trimEnd())]
  let start = 0
  while (start < one.length && start < other.length && one[start] === other[start]) start++
  let end = 0
  while (end < one.length - start && end < other.length - start && one[one.length - 1 - end] === other[other.length - 1 - end]) end++
  const same: [number, number][] = [
    ...Array.from({ length: start }, (_, i): [number, number] => [i, i]),
    ...common(one.slice(start, one.length - end), other.slice(start, other.length - end)).map(([i, j]): [number, number] => [i + start, j + start]),
    ...Array.from({ length: end }, (_, i): [number, number] => [one.length - end + i, other.length - end + i]),
  ]
  const pairs: Pair[] = []
  let [i, j] = [0, 0]
  for (const [a, b] of [...same, [one.length, other.length]]) {
    while (i < a || j < b) {
      pairs.push({ sent: i < a ? { line: i + 1, text: sent[i] } : undefined, now: j < b ? { line: j + 1, text: now[j] } : undefined, same: false })
      if (i < a) i++
      if (j < b) j++
    }
    if (a < one.length || b < other.length) pairs.push({ sent: { line: i + 1, text: sent[i++] }, now: { line: j + 1, text: now[j++] }, same: true })
  }
  return pairs
}

/** A line of the difference: only in what was sent, only in what is there now, in both, or left out. */
export interface Change {
  kind: 'gone' | 'new' | 'same' | 'left'
  line: number
  text: string
}

/** Only what differs, with a few lines around it. */
export function difference(pairs: Pair[], around = 3): Change[] {
  const near = new Uint8Array(pairs.length)
  pairs.forEach(({ same }, at) => {
    if (!same) near.fill(1, Math.max(0, at - around), at + around + 1)
  })
  const all: Change[] = []
  let left = 0
  const leave = () => {
    if (left > 0) all.push({ kind: 'left', line: 0, text: left === 1 ? '1 line is the same' : `${left} lines are the same` })
    left = 0
  }
  for (let at = 0; at < pairs.length; at++) {
    if (!near[at]) {
      left++
      continue
    }
    leave()
    if (pairs[at].same) {
      all.push({ kind: 'same', ...pairs[at].now! })
      continue
    }
    // What went is told before what came in its place.
    let end = at
    while (end < pairs.length && !pairs[end].same) end++
    const block = pairs.slice(at, end)
    for (const { sent } of block) if (sent) all.push({ kind: 'gone', ...sent })
    for (const { now } of block) if (now) all.push({ kind: 'new', ...now })
    at = end - 1
  }
  if (all.length > 0) leave()
  return all
}
