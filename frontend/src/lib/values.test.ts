import { expect, it } from 'vitest'
import type { Field, Line, Opened, Value } from '../../bindings/github.com/risadams/panesthesia/internal/panes'
import { alike, answers, differing, grouped, opens, piecesOf, rowsOf, sorted, tableOf, wordsOf, type One, type Part } from './values'

const value = (kind: string, text: string, inside: Field[] = [], more = false, held = 0): Value => ({ kind, text, style: '', inside, more, held })
const field = (name: string, of: Value, print = '', quiet = false): Field => ({ name, key: null, value: of, quiet, print })
const number = (n: number) => value('number', String(n))
const object = (all: Record<string, Value>, held = 0) => value('object', 'Object', Object.entries(all).map(([name, of]) => field(name, of)), false, held)
const ones = (...values: (Value | undefined)[]): One[] => values.map((of, i) => ({ pane: i + 1, value: of, held: of?.held ?? 0 }))
const read = (parts: Part[]) => parts.map(({ text }) => text).join('')

it('writes a value as a console does', () => {
  const all: [Value | undefined, string][] = [
    [value('string', 'a "b"\n'), '"a \\"b\\"\\n"'],
    [number(3), '3'],
    [undefined, 'not there'],
    [value('function', 'add(a, b)'), 'ƒ add(a, b)'],
    [value('element', 'a#buy'), '<a#buy>'],
    [value('array', 'Array(3)', [field('0', number(1)), field('2', value('object', 'Object'))]), '(3) [1, 2: {…}]'],
    [value('object', 'Kite', [field('name', value('string', 'Delta')), field('fly', value('function', ''))], true), 'Kite {name: "Delta", fly: ƒ, …}'],
    [object({}), '{}'],
    [value('map', 'Map(1)', [{ ...field('', number(1)), key: value('string', 'k') }]), 'Map(1) {"k" => 1}'],
    [value('promise', 'Promise', [field('[[PromiseState]]', value('string', 'pending')), field('[[PromiseResult]]', value('undefined', ''))]), 'Promise {pending}'],
    [value('promise', 'Promise', [field('[[PromiseState]]', value('string', 'fulfilled')), field('[[PromiseResult]]', number(3))]), 'Promise {fulfilled: 3}'],
    [value('object', '{"k" => 1}', [field('key', value('string', 'k'))]), '{"k" => 1}'],
  ]
  for (const [of, words] of all) expect(read(wordsOf(of))).toBe(words)
})

it('marks what differs in an object, and gives each pane its own where there is nothing to open', () => {
  const [small, wide] = [object({ wide: number(390), same: number(1) }), object({ wide: number(1280), same: number(1), only: number(2) })]
  expect(answers(ones(small, wide)).map(({ parts, panes }) => [read(parts), panes])).toEqual([['{wide: differs, same: 1, only: differs}', []]])
  expect(answers(ones(small, wide), { merge: false })).toHaveLength(2)
  expect(answers(ones(number(1), number(2), number(1))).map(({ parts, panes }) => [read(parts), panes])).toEqual([['1', [1, 3]], ['2', [2]]])
  expect(answers(ones(number(1), number(1)))).toEqual([{ parts: [{ text: '1', as: 'number' }], panes: [] }])
  expect(answers(ones(number(1), undefined)).map(({ parts }) => read(parts))).toEqual(['1', 'not there'])
  expect(answers(ones(value('array', 'Array(1)', [field('0', number(1))]), value('array', 'Array(2)', [field('0', number(1)), field('1', number(2))]))).map(({ parts }) => read(parts))).toEqual(['differs [1, differs]'])
})

it('says whether it is known that all are the same', () => {
  expect(alike(ones(number(1), number(1)))).toBe(true)
  expect(alike(ones(number(1), value('string', '1')))).toBe(false)
  expect(alike(ones(object({}), object({})))).toBe(undefined)
  const print = (...prints: string[]) => alike(prints.map((one, i) => ({ pane: i, value: object({}), held: 1, print: one })))
  expect([print('a', 'a'), print('a', 'b'), print('a', '')]).toEqual([true, false, undefined])
})

it('puts what is in a value side by side', () => {
  const opened = (pane: number, ...fields: Field[]): Opened => ({ pane, held: pane, fields, left: 0, problem: '' })
  const box = (held: number) => value('object', 'Object', [], false, held)
  const proto = field('[[Prototype]]', box(9), '', true)
  const rows = rowsOf([
    opened(1, field('10', number(1), 'x'), field('2', number(1), 'x'), field('in', box(3), 'p'), proto),
    opened(2, field('10', number(1), 'x'), field('2', number(2), 'y'), field('in', box(4), 'p'), field('swipe', box(5), 'q'), proto),
    { ...opened(3), problem: 'it has gone' },
  ])
  expect(rows.map(({ name, differs, opens: can }) => [name, differs, can])).toEqual([['2', true, false], ['10', false, false], ['in', false, true], ['swipe', true, true], ['[[Prototype]]', undefined, true]])
  expect(differing(rows).map(({ name }) => name)).toEqual(['2', 'swipe'])
  expect(opens({ pane: 1, value: box(1), held: 1 }) && !opens({ pane: 1, value: value('function', ''), held: 1 })).toBe(true)
})

const line = (id: number, more: Partial<Line> = {}): Line => ({ id, kind: 'log', text: `line ${id}`, given: null, where: '', address: '', calls: [], group: '', in: 0, time: 0, said: [], ...more })

it('takes a line apart, with what each pane said', () => {
  const said = (pane: number, more = {}) => ({ pane, times: 1, text: '', given: null, held: [0, pane], ...more })
  const all = line(1, { given: [value('words', 'state '), number(1)], said: [said(1), said(2, { given: [value('words', 'state '), number(2)] })] })
  const [words, state] = piecesOf(all, [2, 1])
  expect(words.words?.text).toBe('state ')
  expect(state.ones.map(({ value: of, held }) => [of?.text, held])).toEqual([['2', 2], ['1', 1]])
  expect(piecesOf(all, [2])[1].ones).toHaveLength(1)
  expect(piecesOf(line(1), [1])[0].words?.text).toBe('line 1')
})

it('puts lines in their groups, whoever said them later', () => {
  const lines = [line(1, { group: 'open' }), line(2, { in: 1 }), line(3), line(4, { in: 1, group: 'closed' }), line(5, { in: 4 }), line(6, { in: 99 })]
  const at = (open: (one: Line) => boolean) => grouped(lines, open).map(({ line: { id }, deep, inside }) => [id, deep, inside])
  expect(at(({ group }) => group === 'open')).toEqual([[1, 0, 3], [2, 1, 0], [4, 1, 1], [3, 0, 0], [6, 0, 0]])
  expect(at(() => false).map(([id]) => id)).toEqual([1, 3, 6])
  expect(at(() => true)).toHaveLength(6)
})

it('makes one table of what every pane has, and sorts it', () => {
  const row = (name: string, cost: number) => object({ name: value('string', name), cost: number(cost) })
  const list = (...rows: Value[]) => value('table', 'Array', rows.map((of, i) => field(String(i), of)))
  const table = tableOf(ones(list(row('Box', 9), row('Delta', 24), number(5)), list(row('Box', 10))))
  expect(table.columns).toEqual(['name', 'cost', 'Value'])
  expect(answers(table.rows[0].cells[1]).map(({ parts }) => read(parts))).toEqual(['9', '10'])
  expect(answers(table.rows[2].cells[0])).toEqual([])
  expect(sorted(table.rows, 1, false).map(({ name }) => name)).toEqual(['0', '1', '2'])
  expect(sorted(table.rows, 1, true).map(({ name }) => name)).toEqual(['1', '0', '2'])
  expect(sorted(table.rows, -1, true).map(({ name }) => name)).toEqual(['2', '1', '0'])
})
