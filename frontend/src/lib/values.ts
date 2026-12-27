import type { Field, Line, Opened, Value } from '../../bindings/github.com/risadams/panesthesia/internal/panes'

/** A piece of a value, and what it is, which gives it its colour. */
export interface Part {
  text: string
  as?: 'text' | 'number' | 'word' | 'name' | 'element' | 'quiet' | 'wrong' | 'differs'
}

/** What one pane has in a place, or nothing if that isn't there. */
export interface One {
  pane: number
  value?: Value
  /** What Go opens it by, or 0. */
  held: number
  /** The same in two panes if all that is in it is, as far as Go could tell. */
  print?: string
}

const BOXES = ['array', 'object', 'map', 'set', 'promise', 'element']
const isBox = (value?: Value) => value !== undefined && BOXES.includes(value.kind)
/** Whether there is something in it to show under its line. */
export const opens = ({ value, held }: One) => held > 0 && isBox(value)

function key(value?: Value): string {
  return JSON.stringify(value && [value.kind, value.text, value.more, (value.inside ?? []).map((field) => [field.name, field.key && key(field.key), key(field.value)])])
}

/** Whether every pane has the same. It is undefined if they look the same and there is more in them. */
export function alike(ones: One[]): boolean | undefined {
  if (ones.length < 2) return true
  if (ones.every(({ print }) => print)) return ones.every(({ print }) => print === ones[0].print)
  if (ones.some(({ value }) => key(value) !== key(ones[0].value))) return false
  return isBox(ones[0].value) ? undefined : true
}

const BRACKETS: Record<string, [string, string]> = { array: ['[', ']'] }
/** How many of the things in a value are named beside it. */
const FEW = 5

/** One value as words. What is in it is only named if it is asked for. */
export function wordsOf(value: Value | undefined, deep = true): Part[] {
  if (!value) return [{ text: 'not there', as: 'quiet' }]
  const { kind, text } = value
  if (kind === 'string') return [{ text: JSON.stringify(text), as: 'text' }]
  if (['number', 'date', 'regexp'].includes(kind)) return [{ text, as: 'number' }]
  if (['undefined', 'null', 'boolean', 'symbol'].includes(kind)) return [{ text: text || kind, as: 'word' }]
  if (kind === 'function') return [{ text: 'ƒ ', as: 'word' }, { text }]
  if (kind === 'element') return [{ text: `<${text}>`, as: 'element' }]
  if (kind === 'error') return [{ text, as: 'wrong' }]
  if (kind === 'getter') return [{ text: 'worked out when it is read', as: 'quiet' }]
  if (kind === 'words' || text.startsWith('{')) return [{ text }]
  return deep ? together([value]) : [{ text: text === 'Object' ? '{…}' : text, as: 'quiet' }]
}

/** What several panes have in the same place, with a mark for what isn't the same in all of them. */
function together(values: Value[]): Part[] {
  const [{ kind, text }] = values
  if (kind === 'element' || text.startsWith('{')) return wordsOf(values[0])
  const [begins, ends] = BRACKETS[kind] ?? ['{', '}']
  const called = values.some((value) => value.text !== text) ? ({ text: 'differs', as: 'differs' } as const) : { text: text.replace(/^Array(?=\()/, '').replace(/^Object$/, '') }
  const all: Part[] = [...(called.text ? [called, { text: ' ' }] : []), { text: begins }]
  const names = [...new Set(values.flatMap(({ inside }) => (inside ?? []).map(({ name }, at) => name || `\0${at}`)))]
  if (kind === 'promise') {
    const [state, came] = values[0].inside ?? []
    if (values.length > 1 && alike(values.map((value) => ({ pane: 0, value, held: 0 }))) === false) return [...all, { text: 'differs', as: 'differs' }, { text: ends }]
    return [...all, { text: state?.value.text ?? '' }, ...(came && state.value.text !== 'pending' ? [{ text: ': ' }, ...wordsOf(came.value, false)] : []), { text: ends }]
  }
  names.slice(0, FEW).forEach((name, at) => {
    const fields = values.map(({ inside }) => (inside ?? []).find((field, i) => (field.name || `\0${i}`) === name))
    const first = fields.find((field) => field !== undefined) as Field
    if (at) all.push({ text: ', ' })
    if (first.key) all.push(...wordsOf(first.key, false), { text: ' => ' })
    else if (first.name && !(kind === 'array' && first.name === String(at))) all.push({ text: first.name, as: 'name' }, { text: ': ' })
    if (alike(fields.map((field) => ({ pane: 0, value: field?.value, held: 0 }))) === false) all.push({ text: 'differs', as: 'differs' })
    else if (first.value.kind === 'function') all.push({ text: 'ƒ', as: 'word' })
    else if (first.value.kind === 'getter') all.push({ text: '(…)', as: 'quiet' })
    else all.push(...wordsOf(first.value, false))
  })
  if (names.length > FEW || values.some(({ more }) => more)) all.push({ text: names.length ? ', …' : '…', as: 'quiet' })
  return [...all, { text: ends }]
}

/** What panes have, as one answer or as several, each with the panes that it is from. */
export interface Answer {
  parts: Part[]
  /** Nobody, if it is what every pane has. */
  panes: number[]
}
export function answers(ones: One[], how: { deep?: boolean; merge?: boolean } = {}): Answer[] {
  const { deep = true, merge = true } = how
  const present = ones.flatMap(({ value }) => (value ? [value] : []))
  if (!present.length) return []
  if (merge && deep && present.length === ones.length && isBox(present[0]) && present[0].kind !== 'element' && present.every(({ kind }) => kind === present[0].kind)) return [{ parts: together(present), panes: [] }]
  const all = new Map<string, Answer>()
  for (const { pane, value } of ones) {
    const found = all.get(key(value))
    if (found) found.panes.push(pane)
    else all.set(key(value), { parts: wordsOf(value, deep), panes: [pane] })
  }
  return all.size === 1 ? [{ ...[...all.values()][0], panes: [] }] : [...all.values()]
}

/** Something in a value, in every pane that has the value. */
export interface Row {
  name: string
  quiet: boolean
  ones: One[]
  differs: boolean | undefined
  opens: boolean
}

const PROTOTYPE = '[[Prototype]]'
/** Puts what Go found in the same value of several panes side by side. */
export function rowsOf(all: Opened[]): Row[] {
  const good = all.filter(({ problem }) => !problem)
  const found = good.map(({ fields }) => new Map((fields ?? []).map((field) => [field.name, field])))
  const rank = (name: string) => (/^\d+$/.test(name) ? 0 : name === PROTOTYPE ? 2 : 1)
  const names = [...new Set(found.flatMap((fields) => [...fields.keys()]))].sort((a, b) => rank(a) - rank(b) || (rank(a) ? 0 : Number(a) - Number(b)))
  return names.map((name) => {
    const ones = good.map(({ pane }, i): One => {
      const field = found[i].get(name)
      return { pane, value: field?.value, held: field?.value.held ?? 0, print: field?.print }
    })
    const there = ones.filter(({ value }) => value)
    const same = name === PROTOTYPE ? undefined : alike(ones)
    return { name, quiet: found.every((fields) => fields.get(name)?.quiet ?? true), ones, differs: same === undefined ? undefined : !same, opens: there.every(({ held }) => held > 0) }
  })
}
/** What is left when only what differs is wanted. What isn't known stays, because it may. */
export const differing = (rows: Row[]) => rows.filter(({ name, differs }) => name !== PROTOTYPE && differs !== false)

/** Part of a line: words that are the same in every pane, or what each has. */
export interface Piece {
  words?: Value
  ones: One[]
}
/** The panes are in the order that they are wanted in, and not in the one that they answered in. */
export function piecesOf(line: Line, wanted: number[]): Piece[] {
  const said = wanted.flatMap((id) => (line.said ?? []).filter(({ pane }) => pane === id))
  return (line.given ?? [{ kind: 'words', text: line.text, style: '', inside: [], more: false, held: 0 }]).map((value, i) => {
    if (value.kind === 'words') return { words: value, ones: [] }
    return { ones: said.map(({ pane, given, held }) => ({ pane, value: (given ?? line.given)?.[i], held: held?.[i] ?? 0 })) }
  })
}

export interface Placed {
  line: Line
  deep: number
  /** How many lines are in it, if it is a group. */
  inside: number
}
/** Puts every line in its group, and leaves out what is in one that is closed. */
export function grouped(lines: Line[], open: (line: Line) => boolean): Placed[] {
  const there = new Set(lines.map(({ id }) => id))
  const under = new Map<number, Line[]>()
  for (const line of lines) {
    const at = there.has(line.in) ? line.in : 0 // Its group may have been let go before it.
    under.set(at, [...(under.get(at) ?? []), line])
  }
  const all: Placed[] = []
  const count = (id: number): number => (under.get(id) ?? []).reduce((sum, line) => sum + 1 + count(line.id), 0)
  const put = (id: number, deep: number) => {
    for (const line of under.get(id) ?? []) {
      all.push({ line, deep, inside: count(line.id) })
      if (open(line)) put(line.id, deep + 1)
    }
  }
  put(0, 0)
  return all
}

export interface Table {
  columns: string[]
  rows: { name: string; cells: One[][] }[]
  more: boolean
}
/** The column for what has no parts of its own. */
export const WHOLE = 'Value'
/** What console.table was given, side by side. */
export function tableOf(ones: One[]): Table {
  const all = ones.map(({ value }) => new Map((value?.inside ?? []).map((row) => [row.name, row.value])))
  const names = [...new Set(all.flatMap((rows) => [...rows.keys()]))]
  const parts = (value?: Value) => (isBox(value) ? (value?.inside ?? []) : [])
  const columns = [...new Set(all.flatMap((rows) => [...rows.values()].flatMap((value) => parts(value).map(({ name }, i) => name || String(i)))))]
  const whole = all.some((rows) => [...rows.values()].some((value) => !isBox(value)))
  const rows = names.map((name) => ({
    name,
    cells: [...columns, ...(whole ? [WHOLE] : [])].map((column, at) =>
      ones.map(({ pane }, i): One => {
        const value = all[i].get(name)
        const cell = at === columns.length ? (isBox(value) ? undefined : value) : parts(value).find((field, n) => (field.name || String(n)) === column)?.value
        return { pane, value: cell, held: 0 }
      }),
    ),
  }))
  return { columns: whole ? [...columns, WHOLE] : columns, rows, more: ones.some(({ value }) => value?.more) }
}

/** The rows by one column, by what the first pane that has something there has. */
export function sorted(rows: Table['rows'], column: number, down: boolean): Table['rows'] {
  const of = (row: Table['rows'][number]) => (column < 0 ? row.name : row.cells[column].find(({ value }) => value)?.value?.text)
  return [...rows].sort((a, b) => {
    const [one, other] = [of(a), of(b)]
    if (one === undefined || other === undefined) return one === other ? 0 : one === undefined ? 1 : -1
    return one.localeCompare(other, 'en', { numeric: true }) * (down ? -1 : 1)
  })
}
