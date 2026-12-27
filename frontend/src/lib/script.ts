export interface Token {
  text: string
  /** Where it begins. */
  at: number
  kind: 'space' | 'comment' | 'text' | 'pattern' | 'number' | 'word' | 'name' | 'mark'
}

const WORDS = 'async await break case catch class const continue debugger default delete do else export extends false finally for function if import in instanceof let new null of return super switch this throw true try typeof undefined var void while with yield'.split(' ')
const RULE = /(\s+)|(\/\/[^\n]*|\/\*[\s\S]*?(?:\*\/|$))|('(?:\\[\s\S]|[^'\\\n])*'?|"(?:\\[\s\S]|[^"\\\n])*"?|`(?:\\[\s\S]|[^`\\])*`?)|(\d[\w.]*)|([\p{L}_$][\p{L}\p{N}_$]*)|(\?\.(?!\d)|=>|[\s\S])/uy
const PATTERN = /\/(?![*/])(?:\\.|\[(?:\\.|[^\]\\\n])*\]|[^/\\\n[])+\/[a-z]*/uy

/** Whether something can follow it with a dot, as after a value. */
const isValue = (token?: Token) => token !== undefined && (['text', 'pattern', 'number', 'name'].includes(token.kind) || [')', ']', 'this', 'super'].includes(token.text))

/** Cuts a script into what it is made of. It is for colours and for what can be typed next, so it is content with one that isn't finished. */
export function tokens(text: string): Token[] {
  const all: Token[] = []
  let at = 0
  let last: Token | undefined
  while (at < text.length) {
    let found: Token | undefined
    if (text[at] === '/' && !isValue(last)) {
      PATTERN.lastIndex = at
      const pattern = PATTERN.exec(text)?.[0]
      if (pattern) found = { text: pattern, at, kind: 'pattern' }
    }
    if (!found) {
      RULE.lastIndex = at
      const [whole, space, comment, quoted, number, name] = RULE.exec(text) as RegExpExecArray
      const kind = space ? 'space' : comment ? 'comment' : quoted ? 'text' : number ? 'number' : name ? (WORDS.includes(name) && last?.text !== '.' && last?.text !== '?.' ? 'word' : 'name') : 'mark'
      found = { text: whole, at, kind }
    }
    all.push(found)
    if (found.kind !== 'space' && found.kind !== 'comment') last = found
    at += found.text.length
  }
  return all
}

/** The value that ends where these do, or nothing if there is none. */
function value(list: Token[]): string | undefined {
  let i = list.length - 1
  let start = -1
  while (i >= 0) {
    const { text } = list[i]
    if (!isValue(list[i])) return undefined
    if (text === ')' || text === ']') {
      let deep = 0
      for (; i >= 0; i--) {
        if (list[i].kind !== 'mark') continue
        if (')]}'.includes(list[i].text)) deep++
        else if ('([{'.includes(list[i].text) && --deep === 0) break
      }
      if (i < 0) return undefined
      start = i--
      if (list[i]?.text === '?.') i--
      if (isValue(list[i])) continue // What is called, or has it.
    } else start = i--
    if (list[i]?.text !== '.' && list[i]?.text !== '?.') break
    i--
  }
  if (start < 0 || i < -1) return undefined
  if (list[i]?.text === 'new') start = i
  const last = list[list.length - 1]
  return list.slice(start).reduce((text, token) => text + ' '.repeat(Math.max(0, token.at - list[start].at - text.length)) + token.text, '').slice(0, last.at + last.text.length - list[start].at)
}

export interface Typing {
  /** The value whose names are wanted, or nothing for those of the page. */
  of: string
  /** What of the name is there already, and where that begins. */
  part: string
  from: number
}
/** What is being typed just before the caret, if that is a name. */
export function typing(text: string, caret: number): Typing | undefined {
  const all = tokens(text.slice(0, caret))
  const list = all.filter(({ kind }) => kind !== 'space' && kind !== 'comment')
  const last = all.at(-1)
  if (!last || last.kind === 'comment') return undefined
  const named = last.kind === 'name' || last.kind === 'word'
  const part = named ? last.text : ''
  const from = named ? last.at : caret
  if (named) list.pop()
  const before = list.at(-1)
  if (before?.text === '.' || before?.text === '?.') {
    const of = value(list.slice(0, -1))
    return of === undefined ? undefined : { of, part, from }
  }
  if (!part || ['const', 'let', 'var', 'function', 'class'].includes(before?.text ?? '')) return undefined
  return { of: '', part, from }
}

/** The names that a script gives to things of its own. */
export function given(text: string): string[] {
  const list = tokens(text).filter(({ kind }) => kind !== 'space' && kind !== 'comment')
  const all = new Set<string>()
  list.forEach((token, i) => {
    if (token.text === '=>' && list[i - 1]?.kind === 'name') all.add(list[i - 1].text)
    if (!['const', 'let', 'var', 'function', 'class'].includes(token.text) || token.kind !== 'word') return
    if (list[i + 1]?.kind === 'name') all.add(list[i + 1].text)
    else for (let at = i + 1; list[at] && !['=', 'of', 'in', ';'].includes(list[at].text); at++) if (list[at].kind === 'name') all.add(list[at].text)
  })
  return [...all]
}

/** The words of the language that begin so. */
export const wordsLike = (part: string) => (part.length < 2 ? [] : WORDS.filter((word) => word.startsWith(part) && word !== part))
