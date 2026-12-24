/** Something the window can do. */
export interface Tool {
  name: string
  /** A size, a key or a state, shown beside the name. */
  at?: string
  /** Other words that people look for it by. */
  words?: string
  go: () => void
}

const wordsOf = (text: string) => text.toLowerCase().split(/[^\p{L}\p{N}]+/u).filter(Boolean)

/** The tools that have every word of what was typed, or the start of it. Those with it in their name come first. */
export function find(tools: Tool[], query: string): Tool[] {
  const wanted = wordsOf(query)
  const has = (text: string) => {
    const words = wordsOf(text)
    return wanted.every((want) => words.some((word) => word.startsWith(want)))
  }
  const found = tools.filter(({ name, at = '', words = '' }) => has(`${name} ${at} ${words}`))
  return [...found.filter(({ name }) => has(name)), ...found.filter(({ name }) => !has(name))]
}
